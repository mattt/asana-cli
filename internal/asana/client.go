package asana

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

const defaultBaseURL = "https://app.asana.com/api/1.0"

type Client struct {
	baseURL    string
	httpClient *http.Client
	token      string
}

type Task struct {
	GID             string           `json:"gid"`
	Name            string           `json:"name"`
	Completed       bool             `json:"completed"`
	Notes           string           `json:"notes,omitempty"`
	ResourceSubtype string           `json:"resource_subtype,omitempty"`
	PermalinkURL    string           `json:"permalink_url,omitempty"`
	DueOn           string           `json:"due_on,omitempty"`
	CreatedAt       string           `json:"created_at,omitempty"`
	ModifiedAt      string           `json:"modified_at,omitempty"`
	Assignee        *CompactUser     `json:"assignee,omitempty"`
	Projects        []CompactProject `json:"projects,omitempty"`
	Memberships     []TaskMembership `json:"memberships,omitempty"`
}

type CompactUser struct {
	GID  string `json:"gid"`
	Name string `json:"name"`
}

type CompactProject struct {
	GID  string `json:"gid"`
	Name string `json:"name"`
}

type CompactSection struct {
	GID  string `json:"gid"`
	Name string `json:"name"`
}

type TaskMembership struct {
	Project CompactProject `json:"project"`
	Section CompactSection `json:"section"`
}

type Workspace struct {
	GID            string `json:"gid"`
	Name           string `json:"name"`
	IsOrganization bool   `json:"is_organization,omitempty"`
}

type Project struct {
	GID          string       `json:"gid"`
	Name         string       `json:"name"`
	Archived     bool         `json:"archived,omitempty"`
	Notes        string       `json:"notes,omitempty"`
	PermalinkURL string       `json:"permalink_url,omitempty"`
	CreatedAt    string       `json:"created_at,omitempty"`
	ModifiedAt   string       `json:"modified_at,omitempty"`
	Owner        *CompactUser `json:"owner,omitempty"`
	Team         struct {
		GID  string `json:"gid"`
		Name string `json:"name"`
	} `json:"team,omitempty"`
}

type Section struct {
	GID  string `json:"gid"`
	Name string `json:"name"`
}

type Story struct {
	GID       string      `json:"gid"`
	Text      string      `json:"text,omitempty"`
	CreatedAt string      `json:"created_at,omitempty"`
	CreatedBy CompactUser `json:"created_by"`
}

type ListTasksParams struct {
	WorkspaceGID string
	ProjectGID   string
	UserTaskList string
	Assignee     string
	Completed    string
	Limit        int
	Fields       []string
	All          bool
}

type SearchTasksParams struct {
	WorkspaceGID string
	Query        string
	ProjectGID   string
	Assignee     string
	Limit        int
	Fields       []string
}

type CreateTaskInput struct {
	Name         string
	Notes        string
	WorkspaceGID string
	ProjectGID   string
	Assignee     string
	DueOn        string
}

type UpdateTaskInput struct {
	Name      *string
	Notes     *string
	Assignee  *string
	DueOn     *string
	Completed *bool
}

type APIError struct {
	StatusCode int
	Message    string
}

func (e APIError) Error() string {
	return fmt.Sprintf("asana api error (%d): %s", e.StatusCode, e.Message)
}

func NewClient(token string) *Client {
	return &Client{
		baseURL: defaultBaseURL,
		token:   token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) SetHTTPClient(client *http.Client) {
	if client != nil {
		c.httpClient = client
	}
}

func (c *Client) SetBaseURL(baseURL string) {
	c.baseURL = strings.TrimRight(baseURL, "/")
}

func (c *Client) ListTasks(ctx context.Context, params ListTasksParams) ([]Task, error) {
	query := url.Values{}
	if params.WorkspaceGID != "" {
		query.Set("workspace", params.WorkspaceGID)
	}
	if params.ProjectGID != "" {
		query.Set("project", params.ProjectGID)
	}
	if params.UserTaskList != "" {
		query.Set("user_task_list", params.UserTaskList)
	}
	if params.Assignee != "" {
		query.Set("assignee", params.Assignee)
	}
	if params.Completed != "" {
		query.Set("completed_since", params.Completed)
	} else {
		query.Set("completed_since", "now")
	}
	if params.Limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", params.Limit))
	}
	if len(params.Fields) > 0 {
		query.Set("opt_fields", strings.Join(params.Fields, ","))
	}

	return c.listTasks(ctx, "tasks", query, params.All)
}

type UserTaskList struct {
	GID       string `json:"gid"`
	Workspace struct {
		GID string `json:"gid"`
	} `json:"workspace"`
}

type Me struct {
	Workspaces []struct {
		GID string `json:"gid"`
	} `json:"workspaces"`
}

func (c *Client) ListWorkspaces(ctx context.Context) ([]Workspace, error) {
	var response struct {
		Data []Workspace `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, "workspaces", nil, nil, &response); err != nil {
		return nil, err
	}
	return response.Data, nil
}

func (c *Client) GetWorkspace(ctx context.Context, workspaceGID string, fields []string) (Workspace, error) {
	query := url.Values{}
	if len(fields) > 0 {
		query.Set("opt_fields", strings.Join(fields, ","))
	}

	var response struct {
		Data Workspace `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, path.Join("workspaces", workspaceGID), query, nil, &response); err != nil {
		return Workspace{}, err
	}
	return response.Data, nil
}

func (c *Client) ListProjects(ctx context.Context, workspaceGID string, fields []string, limit int, all bool) ([]Project, error) {
	query := url.Values{}
	query.Set("workspace", workspaceGID)
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	if len(fields) > 0 {
		query.Set("opt_fields", strings.Join(fields, ","))
	}

	return c.listProjects(ctx, "projects", query, all)
}

func (c *Client) GetProject(ctx context.Context, projectGID string, fields []string) (Project, error) {
	query := url.Values{}
	if len(fields) > 0 {
		query.Set("opt_fields", strings.Join(fields, ","))
	}

	var response struct {
		Data Project `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, path.Join("projects", projectGID), query, nil, &response); err != nil {
		return Project{}, err
	}
	return response.Data, nil
}

func (c *Client) GetMyUserTaskList(ctx context.Context) (UserTaskList, error) {
	query := url.Values{}
	query.Set("opt_fields", "workspace.gid")

	var response struct {
		Data UserTaskList `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, "users/me/user_task_list", query, nil, &response); err != nil {
		return UserTaskList{}, err
	}
	if response.Data.GID == "" {
		return UserTaskList{}, fmt.Errorf("missing user task list gid in response")
	}
	return response.Data, nil
}

func (c *Client) GetMe(ctx context.Context) (Me, error) {
	query := url.Values{}
	query.Set("opt_fields", "workspaces.gid")

	var response struct {
		Data Me `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, "users/me", query, nil, &response); err != nil {
		return Me{}, err
	}
	return response.Data, nil
}

func (c *Client) ListUserTaskListTasks(ctx context.Context, userTaskListGID string, limit int, completedSince string, fields []string, all bool) ([]Task, error) {
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	if completedSince != "" {
		query.Set("completed_since", completedSince)
	}
	if len(fields) > 0 {
		query.Set("opt_fields", strings.Join(fields, ","))
	}

	return c.listTasks(ctx, path.Join("user_task_lists", userTaskListGID, "tasks"), query, all)
}

func (c *Client) ListSectionTasks(ctx context.Context, sectionGID string, limit int, completedSince string, fields []string, all bool) ([]Task, error) {
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	if completedSince != "" {
		query.Set("completed_since", completedSince)
	}
	if len(fields) > 0 {
		query.Set("opt_fields", strings.Join(fields, ","))
	}
	return c.listTasks(ctx, path.Join("sections", sectionGID, "tasks"), query, all)
}

func (c *Client) ListSections(ctx context.Context, projectGID string, fields []string, limit int, all bool) ([]Section, error) {
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	if len(fields) > 0 {
		query.Set("opt_fields", strings.Join(fields, ","))
	}
	return c.listSections(ctx, path.Join("projects", projectGID, "sections"), query, all)
}

func (c *Client) SearchTasks(ctx context.Context, params SearchTasksParams) ([]Task, error) {
	query := url.Values{}
	query.Set("text", params.Query)
	if params.ProjectGID != "" {
		query.Set("projects.any", params.ProjectGID)
	}
	if params.Assignee != "" {
		query.Set("assignee.any", params.Assignee)
	}
	if params.Limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", params.Limit))
	}
	if len(params.Fields) > 0 {
		query.Set("opt_fields", strings.Join(params.Fields, ","))
	}
	return c.listTasks(ctx, path.Join("workspaces", params.WorkspaceGID, "tasks", "search"), query, false)
}

func (c *Client) ListTaskStories(ctx context.Context, taskGID string, limit int) ([]Story, error) {
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	query.Set("opt_fields", "text,created_at,created_by.name")
	var response struct {
		Data []Story `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, path.Join("tasks", taskGID, "stories"), query, nil, &response); err != nil {
		return nil, err
	}
	return response.Data, nil
}

func (c *Client) GetTask(ctx context.Context, taskGID string, fields []string) (Task, error) {
	query := url.Values{}
	if len(fields) > 0 {
		query.Set("opt_fields", strings.Join(fields, ","))
	}

	var response struct {
		Data Task `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, path.Join("tasks", taskGID), query, nil, &response); err != nil {
		return Task{}, err
	}
	return response.Data, nil
}

func (c *Client) CreateTask(ctx context.Context, input CreateTaskInput) (Task, error) {
	payload := map[string]any{
		"name": input.Name,
	}
	if input.Notes != "" {
		payload["notes"] = input.Notes
	}
	if input.WorkspaceGID != "" {
		payload["workspace"] = input.WorkspaceGID
	}
	if input.ProjectGID != "" {
		payload["projects"] = []string{input.ProjectGID}
	}
	if input.Assignee != "" {
		payload["assignee"] = input.Assignee
	}
	if input.DueOn != "" {
		payload["due_on"] = input.DueOn
	}

	var response struct {
		Data Task `json:"data"`
	}
	if err := c.do(ctx, http.MethodPost, "tasks", nil, map[string]any{"data": payload}, &response); err != nil {
		return Task{}, err
	}
	return response.Data, nil
}

func (c *Client) UpdateTask(ctx context.Context, taskGID string, input UpdateTaskInput) (Task, error) {
	payload := map[string]any{}
	if input.Name != nil {
		payload["name"] = *input.Name
	}
	if input.Notes != nil {
		payload["notes"] = *input.Notes
	}
	if input.Assignee != nil {
		payload["assignee"] = *input.Assignee
	}
	if input.DueOn != nil {
		payload["due_on"] = *input.DueOn
	}
	if input.Completed != nil {
		payload["completed"] = *input.Completed
	}

	var response struct {
		Data Task `json:"data"`
	}
	if err := c.do(ctx, http.MethodPut, path.Join("tasks", taskGID), nil, map[string]any{"data": payload}, &response); err != nil {
		return Task{}, err
	}
	return response.Data, nil
}

func (c *Client) AddComment(ctx context.Context, taskGID, text string) error {
	body := map[string]any{
		"data": map[string]any{
			"text": text,
		},
	}
	return c.do(ctx, http.MethodPost, path.Join("tasks", taskGID, "stories"), nil, body, nil)
}

func (c *Client) listTasks(ctx context.Context, endpoint string, query url.Values, all bool) ([]Task, error) {
	if !all {
		var response struct {
			Data []Task `json:"data"`
		}
		if err := c.do(ctx, http.MethodGet, endpoint, query, nil, &response); err != nil {
			return nil, err
		}
		return response.Data, nil
	}
	return listAll[Task](ctx, c, endpoint, query)
}

func (c *Client) listProjects(ctx context.Context, endpoint string, query url.Values, all bool) ([]Project, error) {
	if !all {
		var response struct {
			Data []Project `json:"data"`
		}
		if err := c.do(ctx, http.MethodGet, endpoint, query, nil, &response); err != nil {
			return nil, err
		}
		return response.Data, nil
	}
	return listAll[Project](ctx, c, endpoint, query)
}

func (c *Client) listSections(ctx context.Context, endpoint string, query url.Values, all bool) ([]Section, error) {
	if !all {
		var response struct {
			Data []Section `json:"data"`
		}
		if err := c.do(ctx, http.MethodGet, endpoint, query, nil, &response); err != nil {
			return nil, err
		}
		return response.Data, nil
	}
	return listAll[Section](ctx, c, endpoint, query)
}

func listAll[T any](ctx context.Context, client *Client, endpoint string, query url.Values) ([]T, error) {
	collected := make([]T, 0)
	nextOffset := ""
	for {
		pageQuery := cloneValues(query)
		if nextOffset != "" {
			pageQuery.Set("offset", nextOffset)
		}
		var response struct {
			Data     []T `json:"data"`
			NextPage struct {
				Offset string `json:"offset"`
			} `json:"next_page"`
		}
		if err := client.do(ctx, http.MethodGet, endpoint, pageQuery, nil, &response); err != nil {
			return nil, err
		}
		collected = append(collected, response.Data...)
		if response.NextPage.Offset == "" {
			break
		}
		nextOffset = response.NextPage.Offset
	}
	return collected, nil
}

func cloneValues(values url.Values) url.Values {
	cloned := url.Values{}
	for key, list := range values {
		copyList := make([]string, len(list))
		copy(copyList, list)
		cloned[key] = copyList
	}
	return cloned
}

func (c *Client) do(ctx context.Context, method, endpoint string, query url.Values, body any, out any) error {
	requestURL := c.baseURL + "/" + strings.TrimLeft(endpoint, "/")
	if len(query) > 0 {
		requestURL += "?" + query.Encode()
	}

	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request body: %w", err)
		}
		reader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, requestURL, reader)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return parseAPIError(resp)
	}
	if out == nil {
		io.Copy(io.Discard, resp.Body)
		return nil
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func parseAPIError(resp *http.Response) error {
	var body struct {
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	data, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(data, &body)
	if len(body.Errors) > 0 && body.Errors[0].Message != "" {
		return APIError{StatusCode: resp.StatusCode, Message: body.Errors[0].Message}
	}
	return APIError{StatusCode: resp.StatusCode, Message: strings.TrimSpace(string(data))}
}
