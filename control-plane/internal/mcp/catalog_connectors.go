package mcp

var connectorActions = []string{"start", "stop", "restart", "reload", "enable", "disable"}

func connectorTools() []Tool {
	return []Tool{
		{
			Name:        "list_connectors",
			Title:       "List connectors",
			Description: "List every host service manager across the fleet (pm2, systemd, docker, ...).",
			ReadOnly:    true,
			Schema:      noArgs(),
			Build: func(a args) (apiCall, error) {
				return apiCall{Method: "GET", Path: "/connectors"}, nil
			},
		},
		{
			Name:        "list_connector_resources",
			Title:       "List connector resources",
			Description: "List the processes/units/containers a connector manages, with their state.",
			ReadOnly:    true,
			Schema:      object(map[string]any{"connector_id": strProp("Connector id.")}, "connector_id"),
			Build: func(a args) (apiCall, error) {
				id, err := a.pathID("connector_id")
				return apiCall{Method: "GET", Path: "/connectors/" + id + "/resources"}, err
			},
		},
		{
			Name:        "get_connector_object_logs",
			Title:       "Get process logs",
			Description: "Recent logs of one process/unit/container managed by a connector. Requires operator.",
			ReadOnly:    true,
			Schema: object(map[string]any{
				"connector_id": strProp("Connector id."),
				"ref":          strProp("Object ref from list_connector_resources (e.g. pm2 process name)."),
				"tail_lines":   intProp("How many trailing lines to return (default 200).", 1, maxTailLines),
			}, "connector_id", "ref"),
			Build: func(a args) (apiCall, error) {
				id, err := a.pathID("connector_id")
				if err != nil {
					return apiCall{}, err
				}
				ref, err := a.pathID("ref")
				return apiCall{Method: "GET", Path: "/connectors/" + id + "/objects/" + ref + "/logs"}, err
			},
			Post: tailPost,
		},
		{
			Name:        "connector_action",
			Title:       "Start/stop/restart a process",
			Description: "Run a lifecycle action on a process/unit/container managed by a connector. Requires operator.",
			Destructive: true,
			Schema: object(map[string]any{
				"connector_id": strProp("Connector id."),
				"ref":          strProp("Object ref from list_connector_resources."),
				"action":       enumProp("Lifecycle action.", connectorActions...),
			}, "connector_id", "ref", "action"),
			Build: buildConnectorAction,
		},
	}
}

func buildConnectorAction(a args) (apiCall, error) {
	id, err := a.pathID("connector_id")
	if err != nil {
		return apiCall{}, err
	}
	ref, err := a.str("ref", true)
	if err != nil {
		return apiCall{}, err
	}
	action, err := a.str("action", true)
	if err != nil {
		return apiCall{}, err
	}
	if !contains(connectorActions, action) {
		return apiCall{}, errInvalidAction
	}
	return apiCall{
		Method: "POST",
		Path:   "/connectors/" + id + "/actions",
		Body:   map[string]any{"action": action, "ref": ref},
	}, nil
}
