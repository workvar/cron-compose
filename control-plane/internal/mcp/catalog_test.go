package mcp

import (
	"strings"
	"testing"
)

// Every tool needs a description, a schema, and must reject calls missing its
// required arguments instead of hitting a malformed REST path.
func TestCatalogShape(t *testing.T) {
	if len(catalog) < 20 {
		t.Fatalf("catalog has only %d tools", len(catalog))
	}
	for name, tool := range catalog {
		if tool.Name != name || tool.Description == "" || tool.Title == "" {
			t.Errorf("%s: missing metadata", name)
		}
		if tool.Schema["type"] != "object" {
			t.Errorf("%s: schema must be an object", name)
		}
		required, _ := tool.Schema["required"].([]string)
		props := tool.Schema["properties"].(map[string]any)
		for _, r := range required {
			if _, ok := props[r]; !ok {
				t.Errorf("%s: required %q not in properties", name, r)
			}
		}
		if len(required) > 0 {
			if _, err := tool.Build(args{}); err == nil {
				t.Errorf("%s: Build accepted empty args", name)
			}
		}
		if tool.ReadOnly && tool.Destructive {
			t.Errorf("%s: cannot be both read-only and destructive", name)
		}
	}
}

func TestPathArgumentsAreEscaped(t *testing.T) {
	call, err := catalog["get_job"].Build(args{"job_id": "../secrets"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(call.Path, "../") || call.Path != "/jobs/..%2Fsecrets" {
		t.Fatalf("path=%s", call.Path)
	}
}

func TestConnectorActionAllowList(t *testing.T) {
	_, err := catalog["connector_action"].Build(args{"connector_id": "c", "ref": "web", "action": "delete"})
	if err == nil {
		t.Fatal("unknown action accepted")
	}
	call, err := catalog["connector_action"].Build(args{"connector_id": "c", "ref": "web", "action": "restart"})
	if err != nil || call.Method != "POST" || call.Path != "/connectors/c/actions" {
		t.Fatalf("call=%+v err=%v", call, err)
	}
}

func TestSetJobEnabled(t *testing.T) {
	on, _ := catalog["set_job_enabled"].Build(args{"job_id": "j", "enabled": true})
	off, _ := catalog["set_job_enabled"].Build(args{"job_id": "j", "enabled": false})
	if on.Path != "/jobs/j/enable" || off.Path != "/jobs/j/disable" {
		t.Fatalf("on=%s off=%s", on.Path, off.Path)
	}
	if _, err := catalog["set_job_enabled"].Build(args{"job_id": "j", "enabled": "yes"}); err == nil {
		t.Fatal("non-boolean accepted")
	}
}
