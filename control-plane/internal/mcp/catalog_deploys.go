package mcp

func deployTools() []Tool {
	return []Tool{
		{
			Name:        "list_deploys",
			Title:       "List deploy projects",
			Description: "List imported deploy projects with repo, branch, target server and process manager.",
			ReadOnly:    true,
			Schema:      noArgs(),
			Build: func(a args) (apiCall, error) {
				return apiCall{Method: "GET", Path: "/deploys"}, nil
			},
		},
		{
			Name:        "get_deploy",
			Title:       "Get deploy project",
			Description: "Get a deploy project's configuration. Environment values and secrets are redacted.",
			ReadOnly:    true,
			Schema:      object(map[string]any{"deploy_id": strProp("Deploy project id from list_deploys.")}, "deploy_id"),
			Build: func(a args) (apiCall, error) {
				id, err := a.pathID("deploy_id")
				return apiCall{Method: "GET", Path: "/deploys/" + id}, err
			},
		},
		{
			Name:        "list_deploy_runs",
			Title:       "List deploy runs",
			Description: "Deploy run history for a project, newest first.",
			ReadOnly:    true,
			Schema:      object(map[string]any{"deploy_id": strProp("Deploy project id.")}, "deploy_id"),
			Build: func(a args) (apiCall, error) {
				id, err := a.pathID("deploy_id")
				return apiCall{Method: "GET", Path: "/deploys/" + id + "/runs"}, err
			},
		},
		{
			Name:        "get_deploy_run",
			Title:       "Get deploy run",
			Description: "Get one deploy run: status, commit, per-step progress and timing.",
			ReadOnly:    true,
			Schema:      object(map[string]any{"run_id": strProp("Deploy run id.")}, "run_id"),
			Build: func(a args) (apiCall, error) {
				id, err := a.pathID("run_id")
				return apiCall{Method: "GET", Path: "/deploy-runs/" + id}, err
			},
		},
		{
			Name:        "get_deploy_run_logs",
			Title:       "Get deploy run logs",
			Description: "Installer and build output of a deploy run. Returns the last tail_lines lines.",
			ReadOnly:    true,
			Schema: object(map[string]any{
				"run_id":     strProp("Deploy run id."),
				"tail_lines": intProp("How many trailing lines to return (default 200).", 1, maxTailLines),
			}, "run_id"),
			Build: func(a args) (apiCall, error) {
				id, err := a.pathID("run_id")
				return apiCall{Method: "GET", Path: "/deploy-runs/" + id + "/logs"}, err
			},
			Post: tailPost,
		},
		{
			Name:        "trigger_deploy",
			Title:       "Trigger deploy",
			Description: "Start a deploy run for a project. Defaults to the project's branch and latest commit. Requires operator.",
			Schema: object(map[string]any{
				"deploy_id": strProp("Deploy project id."),
				"branch":    strProp("Optional branch to deploy."),
				"commit":    strProp("Optional commit SHA to deploy."),
				"apps":      strListProp("Optional subset of app names (monorepo projects)."),
			}, "deploy_id"),
			Build: buildTriggerDeploy,
		},
		{
			Name:        "cancel_deploy_run",
			Title:       "Cancel deploy run",
			Description: "Cancel an in-progress deploy run. Requires operator.",
			Destructive: true,
			Schema:      object(map[string]any{"run_id": strProp("Deploy run id.")}, "run_id"),
			Build: func(a args) (apiCall, error) {
				id, err := a.pathID("run_id")
				return apiCall{Method: "POST", Path: "/deploy-runs/" + id + "/cancel", Body: map[string]any{}}, err
			},
		},
		{
			Name:        "validate_spec",
			Title:       "Validate croncompose.yml",
			Description: "Parse and validate a croncompose.yml document. Returns the parsed spec and any issues.",
			ReadOnly:    true,
			Schema:      object(map[string]any{"yaml": strProp("Full croncompose.yml contents.")}, "yaml"),
			Build: func(a args) (apiCall, error) {
				y, err := a.str("yaml", true)
				return apiCall{Method: "POST", Path: "/deploys/spec/validate", Body: map[string]any{"yaml": y}}, err
			},
		},
	}
}

func buildTriggerDeploy(a args) (apiCall, error) {
	id, err := a.pathID("deploy_id")
	if err != nil {
		return apiCall{}, err
	}
	body := map[string]any{"trigger": "mcp"}
	for _, k := range []string{"branch", "commit"} {
		v, err := a.str(k, false)
		if err != nil {
			return apiCall{}, err
		}
		if v != "" {
			body[k] = v
		}
	}
	apps, err := a.strList("apps")
	if err != nil {
		return apiCall{}, err
	}
	if len(apps) > 0 {
		body["apps"] = apps
	}
	return apiCall{Method: "POST", Path: "/deploys/" + id + "/runs", Body: body}, nil
}
