package mcp

import "net/url"

func fleetTools() []Tool {
	return []Tool{
		{
			Name:        "list_servers",
			Title:       "List servers",
			Description: "List every server (agent) in the fleet with status, OS, labels and last-seen time.",
			ReadOnly:    true,
			Schema:      noArgs(),
			Build: func(a args) (apiCall, error) {
				return apiCall{Method: "GET", Path: "/servers"}, nil
			},
		},
		{
			Name:        "get_server",
			Title:       "Get server",
			Description: "Get one server's detail: status, host facts, labels and agent version.",
			ReadOnly:    true,
			Schema:      object(map[string]any{"server_id": strProp("Server id from list_servers.")}, "server_id"),
			Build: func(a args) (apiCall, error) {
				id, err := a.pathID("server_id")
				return apiCall{Method: "GET", Path: "/servers/" + id}, err
			},
		},
		{
			Name:        "list_server_connectors",
			Title:       "List a server's connectors",
			Description: "List the host service managers (pm2, systemd, docker, ...) detected on one server.",
			ReadOnly:    true,
			Schema:      object(map[string]any{"server_id": strProp("Server id.")}, "server_id"),
			Build: func(a args) (apiCall, error) {
				id, err := a.pathID("server_id")
				return apiCall{Method: "GET", Path: "/servers/" + id + "/connectors"}, err
			},
		},
	}
}

func jobTools() []Tool {
	return []Tool{
		{
			Name:        "list_jobs",
			Title:       "List jobs",
			Description: "List scheduled shell jobs, optionally only those on one server.",
			ReadOnly:    true,
			Schema:      object(map[string]any{"server_id": strProp("Optional server id to filter by.")}),
			Build: func(a args) (apiCall, error) {
				sid, err := a.str("server_id", false)
				q := url.Values{}
				if sid != "" {
					q.Set("server", sid)
				}
				return apiCall{Method: "GET", Path: "/jobs", Query: q}, err
			},
		},
		{
			Name:        "get_job",
			Title:       "Get job",
			Description: "Get a job's schedule, options, enabled state and current script version.",
			ReadOnly:    true,
			Schema:      object(map[string]any{"job_id": strProp("Job id from list_jobs.")}, "job_id"),
			Build: func(a args) (apiCall, error) {
				id, err := a.pathID("job_id")
				return apiCall{Method: "GET", Path: "/jobs/" + id}, err
			},
		},
		{
			Name:        "list_job_runs",
			Title:       "List job runs",
			Description: "Recent run history for a job: status, exit code, start and finish times.",
			ReadOnly:    true,
			Schema:      object(map[string]any{"job_id": strProp("Job id.")}, "job_id"),
			Build: func(a args) (apiCall, error) {
				id, err := a.pathID("job_id")
				return apiCall{Method: "GET", Path: "/jobs/" + id + "/runs"}, err
			},
		},
		{
			Name:        "get_run",
			Title:       "Get job run",
			Description: "Get one job run's status, timing and exit code.",
			ReadOnly:    true,
			Schema:      object(map[string]any{"run_id": strProp("Run id from list_job_runs.")}, "run_id"),
			Build: func(a args) (apiCall, error) {
				id, err := a.pathID("run_id")
				return apiCall{Method: "GET", Path: "/runs/" + id}, err
			},
		},
		{
			Name:        "get_run_logs",
			Title:       "Get job run logs",
			Description: "Captured output of a finished job run. Returns the last tail_lines lines.",
			ReadOnly:    true,
			Schema: object(map[string]any{
				"run_id":     strProp("Run id."),
				"tail_lines": intProp("How many trailing lines to return (default 200).", 1, maxTailLines),
			}, "run_id"),
			Build: func(a args) (apiCall, error) {
				id, err := a.pathID("run_id")
				return apiCall{Method: "GET", Path: "/runs/" + id + "/logs"}, err
			},
			Post: tailPost,
		},
		{
			Name:        "run_job",
			Title:       "Run job now",
			Description: "Trigger a job immediately on its server, outside its schedule. Requires operator.",
			Schema:      object(map[string]any{"job_id": strProp("Job id.")}, "job_id"),
			Build: func(a args) (apiCall, error) {
				id, err := a.pathID("job_id")
				return apiCall{Method: "POST", Path: "/jobs/" + id + "/run", Body: map[string]any{}}, err
			},
		},
		{
			Name:        "set_job_enabled",
			Title:       "Enable or disable job",
			Description: "Turn a job's schedule on or off. Requires operator.",
			Schema: object(map[string]any{
				"job_id":  strProp("Job id."),
				"enabled": boolProp("true to enable scheduling, false to disable."),
			}, "job_id", "enabled"),
			Build: func(a args) (apiCall, error) {
				id, err := a.pathID("job_id")
				if err != nil {
					return apiCall{}, err
				}
				on, err := a.boolean("enabled")
				action := "/disable"
				if on {
					action = "/enable"
				}
				return apiCall{Method: "POST", Path: "/jobs/" + id + action, Body: map[string]any{}}, err
			},
		},
	}
}
