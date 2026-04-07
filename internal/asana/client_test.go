package asana

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListTasksBuildsExpectedQuery(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[{"gid":"1","name":"Task One","completed":false}]}`)
	}))
	defer server.Close()

	client := NewClient("token")
	client.SetBaseURL(server.URL)

	_, err := client.ListTasks(context.Background(), ListTasksParams{
		WorkspaceGID: "555",
		Assignee:     "me",
		Completed:    "now",
		Limit:        5,
		Fields:       []string{"gid", "name"},
	})
	if err != nil {
		t.Fatalf("ListTasks() error = %v", err)
	}
	if !strings.Contains(gotPath, "/tasks?") {
		t.Fatalf("request path = %q, want /tasks query", gotPath)
	}
	for _, fragment := range []string{"workspace=555", "assignee=me", "completed_since=now", "limit=5", "opt_fields=gid%2Cname"} {
		if !strings.Contains(gotPath, fragment) {
			t.Fatalf("request path = %q, missing %q", gotPath, fragment)
		}
	}
}

func TestCreateTaskSendsDataEnvelope(t *testing.T) {
	var got map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":{"gid":"9","name":"Created"}}`)
	}))
	defer server.Close()

	client := NewClient("token")
	client.SetBaseURL(server.URL)

	_, err := client.CreateTask(context.Background(), CreateTaskInput{
		Name:         "Created",
		WorkspaceGID: "999",
		Assignee:     "me",
	})
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	data, ok := got["data"].(map[string]any)
	if !ok {
		t.Fatalf("request body missing data envelope: %#v", got)
	}
	if data["name"] != "Created" {
		t.Fatalf("name = %#v, want Created", data["name"])
	}
	if data["workspace"] != "999" {
		t.Fatalf("workspace = %#v, want 999", data["workspace"])
	}
}
