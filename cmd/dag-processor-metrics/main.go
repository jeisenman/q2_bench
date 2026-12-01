// Command dag-processor-metrics records local daily processor observations.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jeisenman/q2_bench/dagmetrics"
)

func execute(ctx context.Context, args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: dag-processor-metrics record|collect-health|show [--db path] [--region US-01|CA-02] [--date YYYY-MM-DD]")
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	db := flags.String("db", "var/prod-support/dag-processor.sqlite3", "local SQLite database")
	region := flags.String("region", "", "region for show")
	date := flags.String("date", "", "operational date for collect-health")
	podFile := flags.String("pod-file", "", "existing verified regional Kubernetes pod-list JSON for snapshot")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	store := dagmetrics.Store{Path: *db}
	var value any
	switch args[0] {
	case "snapshot":
		var snapshot dagmetrics.Snapshot
		var err error
		if *podFile != "" {
			data, readErr := os.ReadFile(*podFile)
			if readErr != nil {
				return errors.New("cannot read processor pod-list evidence")
			}
			info, statErr := os.Stat(*podFile)
			if statErr != nil {
				return errors.New("cannot identify processor evidence capture time")
			}
			snapshot, err = dagmetrics.ParseSnapshot(data, *region, *date, info.ModTime())
		} else {
			snapshot, err = dagmetrics.CollectSnapshot(ctx, *region, *date)
		}
		if err != nil {
			return err
		}
		if err := store.SaveSnapshot(ctx, snapshot); err != nil {
			return err
		}
		value = snapshot
	case "snapshot-show":
		snapshot, err := store.ReadSnapshot(ctx, *region, *date)
		if err != nil {
			return err
		}
		value = snapshot
	case "window":
		start, end, err := dagmetrics.DailyWindow(*date)
		if err != nil {
			return err
		}
		value = map[string]string{"date": *date, "start_at": start.Format(time.RFC3339), "end_at": end.Format(time.RFC3339), "timezone": "America/New_York"}
	case "record", "collect-health":
		data, err := io.ReadAll(io.LimitReader(in, (1<<20)+1))
		if err != nil || len(data) > 1<<20 {
			return errors.New("input must be a JSON object of at most one MiB")
		}
		var record dagmetrics.Record
		if args[0] == "collect-health" {
			record, err = dagmetrics.FromClusterHealth(data, *date)
		} else {
			err = json.Unmarshal(data, &record)
		}
		if err != nil {
			return errors.New("invalid observation: " + err.Error())
		}
		if err := store.Save(ctx, record); err != nil {
			return err
		}
		rows, err := store.History(ctx, record.Region)
		if err != nil {
			return err
		}
		value = dagmetrics.Totals(record.Region, rows)
	case "show":
		rows, err := store.History(ctx, *region)
		if err != nil {
			return err
		}
		value = struct {
			Records []dagmetrics.Record `json:"records"`
			Totals  dagmetrics.Summary  `json:"totals"`
		}{rows, dagmetrics.Totals(*region, rows)}
	default:
		return errors.New("command must be record, collect-health, or show")
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func main() {
	if err := execute(context.Background(), os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "dag-processor-metrics:", err)
		os.Exit(1)
	}
}
