package main

import (
	"context"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type providerProbe struct {
	name string
	tool string
	args map[string]any
}

func providerProbes(server string) []providerProbe {
	switch server {
	case "airflow":
		return []providerProbe{
			{"Airflow Alpha", "check_airflow_connection", map[string]any{"environment": "alpha"}},
			{"Airflow Staging", "check_airflow_connection", map[string]any{"environment": "staging"}},
			{"Airflow US production", "check_airflow_connection", map[string]any{"environment": "produs"}},
			{"Airflow Canada production", "check_airflow_connection", map[string]any{"environment": "prodca"}},
		}
	case "oms":
		const kql = "DI_Scheduling_CL | take 0"
		return []providerProbe{
			{"OMS US production", "query_oms", map[string]any{
				"environment": "production", "region": "us", "kql": kql, "timespan": "P1D",
			}},
			{"OMS Canada production", "query_oms", map[string]any{
				"environment": "production", "region": "ca", "kql": kql, "timespan": "P1D",
			}},
		}
	default:
		return nil
	}
}

func runProviderProbe(
	parent context.Context, session *mcp.ClientSession, tools []*mcp.Tool, probe providerProbe,
) connectionCheck {
	found := false
	for _, tool := range tools {
		if tool.Name == probe.tool {
			found = true
			break
		}
	}
	if !found {
		return connectionCheck{probe.name, "[x]", "read-only probe tool unavailable"}
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: probe.tool, Arguments: probe.args})
	if err != nil || result == nil || result.IsError {
		return connectionCheck{probe.name, "[x]", probeFailure(ctx, "authenticated read failed")}
	}
	return connectionCheck{probe.name, "[✓]", "authenticated read succeeded"}
}
