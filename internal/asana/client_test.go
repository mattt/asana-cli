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
		All:          false,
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

func TestGetMyUserTaskList(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/me/user_task_list" {
			t.Fatalf("path = %q, want /users/me/user_task_list", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":{"gid":"utl-123","workspace":{"gid":"ws-1"}}}`)
	}))
	defer server.Close()

	client := NewClient("token")
	client.SetBaseURL(server.URL)

	userTaskList, err := client.GetMyUserTaskList(context.Background())
	if err != nil {
		t.Fatalf("GetMyUserTaskList() error = %v", err)
	}
	if userTaskList.GID != "utl-123" {
		t.Fatalf("gid = %q, want utl-123", userTaskList.GID)
	}
	if userTaskList.Workspace.GID != "ws-1" {
		t.Fatalf("workspace.gid = %q, want ws-1", userTaskList.Workspace.GID)
	}
}

func TestListUserTaskListTasks(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[{"gid":"2","name":"My Task"}]}`)
	}))
	defer server.Close()

	client := NewClient("token")
	client.SetBaseURL(server.URL)

	_, err := client.ListUserTaskListTasks(context.Background(), "utl-1", 10, "now", []string{"gid", "name"}, false)
	if err != nil {
		t.Fatalf("ListUserTaskListTasks() error = %v", err)
	}
	if !strings.Contains(gotPath, "/user_task_lists/utl-1/tasks?") {
		t.Fatalf("request path = %q, want user task list tasks path", gotPath)
	}
	for _, fragment := range []string{"limit=10", "completed_since=now", "opt_fields=gid%2Cname"} {
		if !strings.Contains(gotPath, fragment) {
			t.Fatalf("request path = %q, missing %q", gotPath, fragment)
		}
	}
}

func TestGetMe(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/me" {
			t.Fatalf("path = %q, want /users/me", r.URL.Path)
		}
		if !strings.Contains(r.URL.RawQuery, "opt_fields=workspaces.gid") {
			t.Fatalf("query = %q, want opt_fields=workspaces.gid", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":{"workspaces":[{"gid":"w1"}]}}`)
	}))
	defer server.Close()

	client := NewClient("token")
	client.SetBaseURL(server.URL)

	me, err := client.GetMe(context.Background())
	if err != nil {
		t.Fatalf("GetMe() error = %v", err)
	}
	if len(me.Workspaces) != 1 || me.Workspaces[0].GID != "w1" {
		t.Fatalf("workspaces = %#v, want [{gid:w1}]", me.Workspaces)
	}
}

func TestListWorkspaces(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/workspaces" {
			t.Fatalf("path = %q, want /workspaces", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[{"gid":"w1","name":"Team One"}]}`)
	}))
	defer server.Close()

	client := NewClient("token")
	client.SetBaseURL(server.URL)

	workspaces, err := client.ListWorkspaces(context.Background())
	if err != nil {
		t.Fatalf("ListWorkspaces() error = %v", err)
	}
	if len(workspaces) != 1 || workspaces[0].GID != "w1" {
		t.Fatalf("workspaces = %#v, want one workspace with gid w1", workspaces)
	}
}

func TestGetWorkspace(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":{"gid":"w2","name":"Team Two","is_organization":true}}`)
	}))
	defer server.Close()

	client := NewClient("token")
	client.SetBaseURL(server.URL)

	workspace, err := client.GetWorkspace(context.Background(), "w2", []string{"gid", "name", "is_organization"})
	if err != nil {
		t.Fatalf("GetWorkspace() error = %v", err)
	}
	if workspace.GID != "w2" || workspace.Name != "Team Two" || !workspace.IsOrganization {
		t.Fatalf("workspace = %#v, unexpected", workspace)
	}
	if !strings.Contains(gotPath, "/workspaces/w2?") || !strings.Contains(gotPath, "opt_fields=gid%2Cname%2Cis_organization") {
		t.Fatalf("request path = %q, missing expected query", gotPath)
	}
}

func TestListProjects(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[{"gid":"p1","name":"Proj One","archived":false}]}`)
	}))
	defer server.Close()

	client := NewClient("token")
	client.SetBaseURL(server.URL)

	projects, err := client.ListProjects(context.Background(), "w1", []string{"gid", "name", "archived"}, 20, false)
	if err != nil {
		t.Fatalf("ListProjects() error = %v", err)
	}
	if len(projects) != 1 || projects[0].GID != "p1" {
		t.Fatalf("projects = %#v, want one project with gid p1", projects)
	}
	for _, fragment := range []string{"/projects?", "workspace=w1", "opt_fields=gid%2Cname%2Carchived", "limit=20"} {
		if !strings.Contains(gotPath, fragment) {
			t.Fatalf("request path = %q, missing %q", gotPath, fragment)
		}
	}
}

func TestGetProject(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":{"gid":"p2","name":"Proj Two","archived":true}}`)
	}))
	defer server.Close()

	client := NewClient("token")
	client.SetBaseURL(server.URL)

	project, err := client.GetProject(context.Background(), "p2", []string{"gid", "name", "archived"})
	if err != nil {
		t.Fatalf("GetProject() error = %v", err)
	}
	if project.GID != "p2" || project.Name != "Proj Two" || !project.Archived {
		t.Fatalf("project = %#v, unexpected", project)
	}
	if !strings.Contains(gotPath, "/projects/p2?") || !strings.Contains(gotPath, "opt_fields=gid%2Cname%2Carchived") {
		t.Fatalf("request path = %q, missing expected query", gotPath)
	}
}
