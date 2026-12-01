package dagmetrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

// ContainerSnapshot contains only identified processor container status fields.
type ContainerSnapshot struct {
	Pod                string `json:"pod"`
	CurrentPodRestarts *int64 `json:"current_pod_restarts"`
	PriorStartedAt     string `json:"prior_started_at,omitempty"`
	PriorFinishedAt    string `json:"prior_finished_at,omitempty"`
	PriorReason        string `json:"prior_reason,omitempty"`
	CurrentStartedAt   string `json:"current_started_at,omitempty"`
}

// Snapshot is current Kubernetes evidence, never a full-window historical total.
type Snapshot struct {
	Date                  string              `json:"date"`
	Region                string              `json:"region"`
	Context               string              `json:"context"`
	ObservedAt            string              `json:"observed_at"`
	CurrentPodRestarts    *int64              `json:"current_processor_pod_restart_sum"`
	RetainedWindowMinimum int64               `json:"retained_prior_terminations_in_window_minimum"`
	Containers            []ContainerSnapshot `json:"containers"`
	Scope                 string              `json:"scope"`
}

// CollectSnapshot performs one bounded read in the region's verified context.
func CollectSnapshot(ctx context.Context, region, date string) (Snapshot, error) {
	contexts := map[string]string{"US-01": "l3-us01", "CA-02": "l3-ca02"}
	cluster, ok := contexts[region]
	if !ok {
		return Snapshot{}, errors.New("region must be US-01 or CA-02")
	}
	if _, _, err := DailyWindow(date); err != nil {
		return Snapshot{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "kubectl", "--context", cluster, "--namespace", "scheduler", "get", "pods", "--selector", "component=dag-processor,release=airflow", "--output", "json").Output()
	if err != nil {
		return Snapshot{}, errors.New("processor snapshot unavailable from the selected regional Kubernetes context")
	}
	return ParseSnapshot(data, region, date, time.Now().UTC())
}

// ParseSnapshot accepts only the live-verified processor labels and container.
func ParseSnapshot(data []byte, region, date string, observed time.Time) (Snapshot, error) {
	start, end, err := DailyWindow(date)
	if err != nil {
		return Snapshot{}, err
	}
	contexts := map[string]string{"US-01": "l3-us01", "CA-02": "l3-ca02"}
	cluster, ok := contexts[region]
	if !ok {
		return Snapshot{}, errors.New("region must be US-01 or CA-02")
	}
	var payload struct {
		Items []struct {
			Metadata struct {
				Name   string            `json:"name"`
				Labels map[string]string `json:"labels"`
			} `json:"metadata"`
			Spec struct {
				Containers []struct {
					Name string `json:"name"`
				} `json:"containers"`
			} `json:"spec"`
			Status struct {
				ContainerStatuses []struct {
					Name     string `json:"name"`
					Restarts *int64 `json:"restartCount"`
					Last     struct {
						Terminated *struct {
							Start  string `json:"startedAt"`
							End    string `json:"finishedAt"`
							Reason string `json:"reason"`
						} `json:"terminated"`
					} `json:"lastState"`
					State struct {
						Running *struct {
							Start string `json:"startedAt"`
						} `json:"running"`
					} `json:"state"`
				} `json:"containerStatuses"`
			} `json:"status"`
		} `json:"items"`
	}
	if json.Unmarshal(data, &payload) != nil || payload.Items == nil {
		return Snapshot{}, errors.New("processor pod list is invalid")
	}
	result := Snapshot{Date: date, Region: region, Context: cluster, ObservedAt: observed.UTC().Format(time.RFC3339Nano), Containers: []ContainerSnapshot{}, Scope: "Current identified processor containers only. Deleted pods and earlier attempts are absent. Counter sum and retained-event minimum are not historical totals. DAG processing error count remains unknown."}
	allKnown := true
	sum := int64(0)
	for _, pod := range payload.Items {
		if pod.Metadata.Labels["component"] != "dag-processor" || pod.Metadata.Labels["release"] != "airflow" {
			continue
		}
		if pod.Metadata.Name == "" {
			return Snapshot{}, errors.New("identified processor pod has no name")
		}
		declared := false
		for _, c := range pod.Spec.Containers {
			if c.Name == "dag-processor" {
				declared = true
			}
		}
		if !declared {
			return Snapshot{}, errors.New("identified pod has no declared dag-processor container")
		}
		item := ContainerSnapshot{Pod: pod.Metadata.Name}
		found := false
		for _, status := range pod.Status.ContainerStatuses {
			if status.Name != "dag-processor" {
				continue
			}
			if found {
				return Snapshot{}, errors.New("processor container status is duplicated")
			}
			found = true
			if status.Restarts != nil {
				if *status.Restarts < 0 {
					return Snapshot{}, errors.New("processor restart counter is invalid")
				}
				item.CurrentPodRestarts = status.Restarts
				sum += *status.Restarts
			} else {
				allKnown = false
			}
			if status.Last.Terminated != nil {
				last := status.Last.Terminated
				item.PriorStartedAt = last.Start
				item.PriorFinishedAt = last.End
				item.PriorReason = last.Reason
				for _, stamp := range []string{last.Start, last.End} {
					if _, err := time.Parse(time.RFC3339Nano, stamp); err != nil {
						return Snapshot{}, errors.New("prior processor attempt timestamps are invalid")
					}
				}
				finished, _ := time.Parse(time.RFC3339Nano, last.End)
				if !finished.Before(start) && finished.Before(end) {
					result.RetainedWindowMinimum++
				}
			}
			if status.State.Running != nil {
				item.CurrentStartedAt = status.State.Running.Start
				if _, err := time.Parse(time.RFC3339Nano, item.CurrentStartedAt); err != nil {
					return Snapshot{}, errors.New("current processor start timestamp is invalid")
				}
			}
		}
		if !found {
			allKnown = false
		}
		result.Containers = append(result.Containers, item)
	}
	if allKnown && len(result.Containers) > 0 {
		result.CurrentPodRestarts = &sum
	}
	return result, nil
}

// SaveSnapshot replaces a day's current snapshot without adding it to daily totals.
func (s Store) SaveSnapshot(ctx context.Context, snapshot Snapshot) error {
	if _, _, err := DailyWindow(snapshot.Date); err != nil {
		return err
	}
	if (snapshot.Region != "US-01" && snapshot.Region != "CA-02") || snapshot.ObservedAt == "" {
		return errors.New("snapshot region and observation timestamp are required")
	}
	payload, err := json.Marshal(snapshot)
	if err != nil {
		return errors.New("cannot encode processor snapshot")
	}
	_, err = s.run(ctx, schema+`CREATE TABLE IF NOT EXISTS dag_processor_snapshots(date TEXT NOT NULL,region TEXT NOT NULL,observed_at TEXT NOT NULL,payload TEXT NOT NULL,PRIMARY KEY(date,region)) WITHOUT ROWID;
 INSERT INTO dag_processor_snapshots VALUES (`+textSQL(snapshot.Date)+`,`+textSQL(snapshot.Region)+`,`+textSQL(snapshot.ObservedAt)+`,`+textSQL(string(payload))+`)
 ON CONFLICT(date,region) DO UPDATE SET observed_at=excluded.observed_at,payload=excluded.payload WHERE excluded.observed_at>=observed_at;`, true)
	return err
}

// ReadSnapshot returns the latest retained current-pod evidence for one day.
func (s Store) ReadSnapshot(ctx context.Context, region, date string) (*Snapshot, error) {
	out, err := s.run(ctx, `SELECT payload FROM dag_processor_snapshots WHERE date=`+textSQL(date)+` AND region=`+textSQL(region), false)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		Payload string `json:"payload"`
	}
	if len(out) == 0 {
		return nil, nil
	}
	if json.Unmarshal(out, &rows) != nil || len(rows) > 1 {
		return nil, fmt.Errorf("processor snapshot history is invalid")
	}
	if len(rows) == 0 {
		return nil, nil
	}
	var snapshot Snapshot
	if json.Unmarshal([]byte(rows[0].Payload), &snapshot) != nil {
		return nil, errors.New("processor snapshot is invalid")
	}
	return &snapshot, nil
}
