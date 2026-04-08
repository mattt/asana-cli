package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattt/asana-cli/internal/asana"
	"github.com/mattt/asana-cli/internal/output"
	"github.com/spf13/cobra"
)

var tasksCmd = &cobra.Command{
	Use:   "tasks",
	Short: "Manage tasks (defaults to list)",
	Args:  cobra.NoArgs,
	RunE:  runTasksList,
}

var tasksListCmd = &cobra.Command{
	Use:   "list",
	Short: "List tasks",
	RunE:  runTasksList,
}

var tasksGetCmd = &cobra.Command{
	Use:   "view <task-gid-or-url>",
	Short: "View task details",
	Aliases: []string{
		"get",
		"show",
	},
	Args: cobra.ExactArgs(1),
	RunE: runTasksView,
}

var tasksCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a task",
	RunE:  runTasksCreate,
}

var tasksUpdateCmd = &cobra.Command{
	Use:   "edit <task-gid-or-url>",
	Short: "Edit a task",
	Aliases: []string{
		"update",
	},
	Args: cobra.ExactArgs(1),
	RunE: runTasksEdit,
}

var tasksCommentCmd = &cobra.Command{
	Use:   "comment <task-gid-or-url>",
	Short: "Add a task comment",
	Args:  cobra.ExactArgs(1),
	RunE:  runTasksComment,
}

var tasksSetDueCmd = &cobra.Command{
	Use:   "set-due <task-gid-or-url> --due-on YYYY-MM-DD",
	Short: "Set task due date",
	Args:  cobra.ExactArgs(1),
	RunE:  runTasksSetDue,
}

var tasksCompleteCmd = &cobra.Command{
	Use:   "complete <task-gid-or-url>",
	Short: "Set completed state",
	Args:  cobra.ExactArgs(1),
	RunE:  runTasksComplete,
}

var tasksSearchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search tasks in a workspace",
	RunE:  runTasksSearch,
}

var (
	listWorkspace string
	listProject   string
	listSection   string
	listAssignee  string
	listCompleted string
	listLimit     int
	listAll       bool
	listFields    []string

	getFields []string
	viewWeb   bool

	createName      string
	createNotes     string
	createWorkspace string
	createProject   string
	createAssignee  string
	createDueOn     string

	updateName      string
	updateNotes     string
	updateAssignee  string
	updateDueOn     string
	updateCompleted string

	commentBody string

	setDueOn string

	completeValue bool

	searchWorkspace string
	searchQuery     string
	searchProject   string
	searchAssignee  string
	searchLimit     int
	searchFields    []string
)

func init() {
	rootCmd.AddCommand(tasksCmd)
	tasksCmd.AddCommand(
		tasksListCmd,
		tasksGetCmd,
		tasksCreateCmd,
		tasksUpdateCmd,
		tasksCommentCmd,
		tasksSetDueCmd,
		tasksCompleteCmd,
		tasksSearchCmd,
	)

	tasksListCmd.Flags().StringVar(&listWorkspace, "workspace", "", "Workspace GID or exact name")
	tasksListCmd.Flags().StringVar(&listProject, "project", "", "Project GID")
	tasksListCmd.Flags().StringVar(&listSection, "section", "", "Section GID")
	tasksListCmd.Flags().StringVar(&listAssignee, "assignee", "", "Assignee filter (e.g. me or user gid)")
	tasksListCmd.Flags().StringVar(&listCompleted, "completed-since", "now", "Show tasks completed since timestamp or 'now'")
	tasksListCmd.Flags().IntVar(&listLimit, "limit", 20, "Maximum tasks to return")
	tasksListCmd.Flags().BoolVar(&listAll, "all", false, "Fetch all tasks across pages")
	tasksListCmd.Flags().StringSliceVar(&listFields, "fields", []string{"gid", "name", "completed", "due_on"}, "Task fields to fetch")
	tasksListCmd.Flags().Lookup("all").NoOptDefVal = "true"

	tasksGetCmd.Flags().StringSliceVar(
		&getFields,
		"fields",
		[]string{
			"gid",
			"name",
			"notes",
			"completed",
			"due_on",
			"resource_subtype",
			"permalink_url",
			"created_at",
			"modified_at",
			"assignee.name",
			"projects.name",
			"memberships.project.name",
			"memberships.section.name",
		},
		"Task fields to fetch",
	)
	tasksGetCmd.Flags().BoolVarP(&viewWeb, "web", "w", false, "Open task in browser")

	tasksCreateCmd.Flags().StringVar(&createName, "name", "", "Task name")
	tasksCreateCmd.Flags().StringVar(&createNotes, "notes", "", "Task notes")
	tasksCreateCmd.Flags().StringVar(&createWorkspace, "workspace", "", "Workspace GID or exact name")
	tasksCreateCmd.Flags().StringVar(&createProject, "project", "", "Project GID")
	tasksCreateCmd.Flags().StringVar(&createAssignee, "assignee", "", "Assignee (me or user gid)")
	tasksCreateCmd.Flags().StringVar(&createDueOn, "due-on", "", "Due date in YYYY-MM-DD")
	tasksCreateCmd.MarkFlagRequired("name")

	tasksUpdateCmd.Flags().StringVar(&updateName, "name", "", "Task name")
	tasksUpdateCmd.Flags().StringVar(&updateNotes, "notes", "", "Task notes")
	tasksUpdateCmd.Flags().StringVar(&updateAssignee, "assignee", "", "Assignee (me or user gid)")
	tasksUpdateCmd.Flags().StringVar(&updateDueOn, "due-on", "", "Due date in YYYY-MM-DD")
	tasksUpdateCmd.Flags().StringVar(&updateCompleted, "completed", "", "Completed state: true or false")

	tasksCommentCmd.Flags().StringVar(&commentBody, "body", "", "Comment body")
	tasksCommentCmd.Flags().StringVar(&commentBody, "text", "", "Comment body (deprecated alias)")
	_ = tasksCommentCmd.Flags().MarkHidden("text")

	tasksSetDueCmd.Flags().StringVar(&setDueOn, "due-on", "", "Due date in YYYY-MM-DD")
	tasksSetDueCmd.MarkFlagRequired("due-on")

	tasksCompleteCmd.Flags().BoolVar(&completeValue, "completed", true, "Completed state")

	tasksSearchCmd.Flags().StringVar(&searchWorkspace, "workspace", "", "Workspace GID or exact name")
	tasksSearchCmd.Flags().StringVar(&searchQuery, "query", "", "Search query")
	tasksSearchCmd.Flags().StringVar(&searchProject, "project", "", "Project GID")
	tasksSearchCmd.Flags().StringVar(&searchAssignee, "assignee", "", "Assignee (me or user gid)")
	tasksSearchCmd.Flags().IntVar(&searchLimit, "limit", 20, "Maximum tasks to return")
	tasksSearchCmd.Flags().StringSliceVar(&searchFields, "fields", []string{"gid", "name", "completed", "due_on"}, "Task fields to fetch")
	_ = tasksSearchCmd.MarkFlagRequired("query")
}

func runTasksList(cmd *cobra.Command, _ []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}

	projectGID := resolveIdentifier(listProject, asana.ResourceProject)
	sectionGID := strings.TrimSpace(listSection)
	if projectGID != "" && strings.TrimSpace(listWorkspace) != "" {
		return errors.New("--project cannot be combined with --workspace")
	}
	if projectGID != "" && strings.TrimSpace(listAssignee) != "" {
		return errors.New("--project cannot be combined with --assignee")
	}
	if sectionGID != "" && projectGID != "" {
		return errors.New("--section cannot be combined with --project")
	}
	if sectionGID != "" && strings.TrimSpace(listWorkspace) != "" {
		return errors.New("--section cannot be combined with --workspace")
	}
	if sectionGID != "" && strings.TrimSpace(listAssignee) != "" {
		return errors.New("--section cannot be combined with --assignee")
	}

	preferMyTasks := strings.TrimSpace(listWorkspace) == "" && strings.TrimSpace(listAssignee) == "" && sectionGID == ""

	selection := workspaceSelection{}
	if projectGID != "" {
		selection.Source = "project"
	} else if sectionGID != "" {
		selection.Source = "section"
	} else if preferMyTasks {
		taskList, taskListErr := s.Client.GetMyUserTaskList(context.Background())
		if taskListErr == nil {
			selection.Source = "my-tasks"
			selection.UserTaskListID = taskList.GID
			selection.WorkspaceGID = taskList.Workspace.GID
		} else {
			selection, err = resolveWorkspaceSelection(context.Background(), s, listWorkspace, true)
			if err != nil {
				return fmt.Errorf("resolve list scope: %w (and failed to resolve My Tasks: %v)", err, taskListErr)
			}
		}
	} else {
		selection, err = resolveWorkspaceSelection(context.Background(), s, listWorkspace, true)
		if err != nil {
			return err
		}
	}

	var tasks []asana.Task
	effectiveAssignee := ""
	effectiveListFields := append([]string(nil), listFields...)
	if selection.Source == "project" {
		params := asana.ListTasksParams{
			ProjectGID: projectGID,
			Completed:  listCompleted,
			Limit:      listLimit,
			Fields:     effectiveListFields,
			All:        listAll,
		}
		tasks, err = s.Client.ListTasks(context.Background(), params)
		if err != nil {
			return err
		}
	} else if selection.Source == "section" {
		tasks, err = s.Client.ListSectionTasks(context.Background(), sectionGID, listLimit, listCompleted, listFields, listAll)
		if err != nil {
			return err
		}
	} else if selection.Source == "my-tasks" && selection.UserTaskListID != "" {
		tasks, err = s.Client.ListUserTaskListTasks(context.Background(), selection.UserTaskListID, listLimit, listCompleted, listFields, listAll)
		if err != nil {
			return fmt.Errorf("list My Tasks: %w", err)
		}
	} else {
		assignee := strings.TrimSpace(listAssignee)
		if assignee == "" {
			assignee = "me"
		}
		effectiveAssignee = assignee
		if assignee != "" && !strings.EqualFold(assignee, "me") {
			effectiveListFields = ensureField(effectiveListFields, "assignee.name")
		}
		params := asana.ListTasksParams{
			WorkspaceGID: selection.WorkspaceGID,
			Assignee:     assignee,
			Completed:    listCompleted,
			Limit:        listLimit,
			Fields:       effectiveListFields,
			All:          listAll,
		}
		tasks, err = s.Client.ListTasks(context.Background(), params)
		if err != nil {
			return err
		}
	}
	if currentOutputFormat() == "json" {
		return writeJSON(cmd, tasks)
	}
	scopeSummary := ""
	emptyMessage := ""
	if selection.Source == "project" {
		scopeSummary = fmt.Sprintf("project %s (completed-since=%s)", projectGID, listCompleted)
		emptyMessage = fmt.Sprintf("No tasks found in project %s (completed-since=%s).", projectGID, listCompleted)
	} else if selection.Source == "section" {
		scopeSummary = fmt.Sprintf("section %s (completed-since=%s)", sectionGID, listCompleted)
		emptyMessage = fmt.Sprintf("No tasks found in section %s (completed-since=%s).", sectionGID, listCompleted)
	} else if selection.Source == "my-tasks" {
		scopeSummary = fmt.Sprintf("My Tasks (completed-since=%s)", listCompleted)
		emptyMessage = "No tasks found in My Tasks."
	} else {
		workspaceLabel := selection.WorkspaceGID
		if selection.WorkspaceName != "" {
			workspaceLabel = fmt.Sprintf("%s (%s)", selection.WorkspaceName, selection.WorkspaceGID)
		}
		scopeSummary = fmt.Sprintf("workspace %s (%s, assignee=%s, completed-since=%s)", workspaceLabel, selection.Source, effectiveAssignee, listCompleted)
		if selection.WorkspaceName != "" {
			emptyMessage = fmt.Sprintf(
				"No tasks found in workspace %s for assignee %s (completed-since=%s).",
				selection.WorkspaceName,
				effectiveAssignee,
				listCompleted,
			)
		} else {
			emptyMessage = fmt.Sprintf(
				"No tasks found in workspace %s for assignee %s (completed-since=%s).",
				selection.WorkspaceGID,
				effectiveAssignee,
				listCompleted,
			)
		}
	}
	showAssigneeColumn := effectiveAssignee != "" && !strings.EqualFold(effectiveAssignee, "me")
	return writeTaskListText(cmd.OutOrStdout(), cmd.ErrOrStderr(), selection.Warning, scopeSummary, tasks, emptyMessage, listLimit, showAssigneeColumn)
}

func runTasksView(cmd *cobra.Command, args []string) error {
	return runTasksViewByIdentifier(cmd, args[0])
}

func runTasksViewByIdentifier(cmd *cobra.Command, identifier string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	taskGID := resolveIdentifier(identifier, asana.ResourceTask)
	if viewWeb {
		return openTaskWithSession(taskGID, s)
	}
	task, err := s.Client.GetTask(context.Background(), taskGID, getFields)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return writeJSON(cmd, task)
	}
	return writeTaskDetailsText(cmd.OutOrStdout(), task)
}

func runTasksCreate(cmd *cobra.Command, _ []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	selection, err := resolveWorkspaceSelection(context.Background(), s, createWorkspace, false)
	if err != nil && createProject == "" {
		return err
	}
	workspace := selection.WorkspaceGID
	if workspace == "" && createProject == "" {
		return errors.New("create requires --workspace (or configured default workspace) or --project")
	}
	if createDueOn != "" {
		resolved, err := resolveDate(createDueOn, time.Now())
		if err != nil {
			return err
		}
		createDueOn = resolved
	}

	input := asana.CreateTaskInput{
		Name:         createName,
		Notes:        createNotes,
		WorkspaceGID: workspace,
		ProjectGID:   resolveIdentifier(createProject, asana.ResourceProject),
		Assignee:     createAssignee,
		DueOn:        createDueOn,
	}
	task, err := s.Client.CreateTask(context.Background(), input)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return writeJSON(cmd, task)
	}
	return output.WriteText(cmd.OutOrStdout(), "Created task %s: %s\n", task.GID, task.Name)
}

func runTasksEdit(cmd *cobra.Command, args []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}

	var input asana.UpdateTaskInput
	changes := 0
	if updateName != "" {
		input.Name = &updateName
		changes++
	}
	if updateNotes != "" {
		input.Notes = &updateNotes
		changes++
	}
	if updateAssignee != "" {
		input.Assignee = &updateAssignee
		changes++
	}
	if updateDueOn != "" {
		resolved, err := resolveDate(updateDueOn, time.Now())
		if err != nil {
			return err
		}
		input.DueOn = &resolved
		changes++
	}
	if updateCompleted != "" {
		value, err := parseBool(updateCompleted)
		if err != nil {
			return err
		}
		input.Completed = &value
		changes++
	}
	if changes == 0 {
		return errors.New("no update flags provided")
	}

	taskGID := resolveIdentifier(args[0], asana.ResourceTask)
	task, err := s.Client.UpdateTask(context.Background(), taskGID, input)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return writeJSON(cmd, task)
	}
	return output.WriteText(cmd.OutOrStdout(), "Updated task %s.\n", task.GID)
}

func runTasksComment(cmd *cobra.Command, args []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	taskGID := resolveIdentifier(args[0], asana.ResourceTask)
	body := strings.TrimSpace(commentBody)
	if body == "" {
		text, err := editTaskComment(context.Background(), s.Client, taskGID)
		if err != nil {
			return err
		}
		body = text
	}
	if body == "" {
		return errors.New("comment body cannot be empty")
	}
	if err := s.Client.AddComment(context.Background(), taskGID, body); err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return writeJSON(cmd, map[string]any{"ok": true, "task_gid": taskGID})
	}
	return output.WriteText(cmd.OutOrStdout(), "Added comment to task %s.\n", taskGID)
}

func runTasksSetDue(cmd *cobra.Command, args []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	resolvedDueOn, err := resolveDate(setDueOn, time.Now())
	if err != nil {
		return err
	}
	input := asana.UpdateTaskInput{DueOn: &resolvedDueOn}
	taskGID := resolveIdentifier(args[0], asana.ResourceTask)
	task, err := s.Client.UpdateTask(context.Background(), taskGID, input)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return writeJSON(cmd, task)
	}
	return output.WriteText(cmd.OutOrStdout(), "Set due date for task %s to %s.\n", task.GID, resolvedDueOn)
}

func runTasksComplete(cmd *cobra.Command, args []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	input := asana.UpdateTaskInput{Completed: &completeValue}
	taskGID := resolveIdentifier(args[0], asana.ResourceTask)
	task, err := s.Client.UpdateTask(context.Background(), taskGID, input)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return writeJSON(cmd, task)
	}
	return output.WriteText(cmd.OutOrStdout(), "Set completed=%t for task %s.\n", completeValue, task.GID)
}

func parseBool(value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "t", "1", "yes", "y":
		return true, nil
	case "false", "f", "0", "no", "n":
		return false, nil
	default:
		return false, fmt.Errorf("invalid boolean value %q for --completed", value)
	}
}

func writeTaskDetailsText(w io.Writer, task asana.Task) error {
	labelStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("241"))
	valueStyle := lipgloss.NewStyle()
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))

	status := "open"
	if task.Completed {
		status = "completed"
	}

	assignee := "(unassigned)"
	if task.Assignee != nil && strings.TrimSpace(task.Assignee.Name) != "" {
		assignee = task.Assignee.Name
	}

	dueOn := task.DueOn
	if strings.TrimSpace(dueOn) == "" {
		dueOn = "-"
	}

	resourceSubtype := task.ResourceSubtype
	if strings.TrimSpace(resourceSubtype) == "" {
		resourceSubtype = "-"
	}

	projects := "-"
	if len(task.Projects) > 0 {
		names := make([]string, 0, len(task.Projects))
		for _, project := range task.Projects {
			if strings.TrimSpace(project.Name) != "" {
				names = append(names, project.Name)
			}
		}
		if len(names) > 0 {
			projects = strings.Join(names, ", ")
		}
	}

	sections := "-"
	if len(task.Memberships) > 0 {
		names := make([]string, 0, len(task.Memberships))
		for _, membership := range task.Memberships {
			if strings.TrimSpace(membership.Section.Name) != "" {
				names = append(names, membership.Section.Name)
			}
		}
		if len(names) > 0 {
			sections = strings.Join(names, ", ")
		}
	}

	notes := strings.TrimSpace(task.Notes)
	if notes == "" {
		notes = "(no notes)"
	}

	lines := []string{
		titleStyle.Render(task.Name),
		fmt.Sprintf("%s %s", labelStyle.Render("ID"), valueStyle.Render(task.GID)),
		fmt.Sprintf("%s %s", labelStyle.Render("Status"), valueStyle.Render(status)),
		fmt.Sprintf("%s %s", labelStyle.Render("Assignee"), valueStyle.Render(assignee)),
		fmt.Sprintf("%s %s", labelStyle.Render("Due"), valueStyle.Render(dueOn)),
		fmt.Sprintf("%s %s", labelStyle.Render("Type"), valueStyle.Render(resourceSubtype)),
		fmt.Sprintf("%s %s", labelStyle.Render("Projects"), valueStyle.Render(projects)),
		fmt.Sprintf("%s %s", labelStyle.Render("Sections"), valueStyle.Render(sections)),
	}
	if strings.TrimSpace(task.PermalinkURL) != "" {
		lines = append(lines, fmt.Sprintf("%s %s", labelStyle.Render("URL"), valueStyle.Render(task.PermalinkURL)))
	}
	if strings.TrimSpace(task.CreatedAt) != "" {
		lines = append(lines, fmt.Sprintf("%s %s", labelStyle.Render("Created"), valueStyle.Render(task.CreatedAt)))
	}
	if strings.TrimSpace(task.ModifiedAt) != "" {
		lines = append(lines, fmt.Sprintf("%s %s", labelStyle.Render("Modified"), valueStyle.Render(task.ModifiedAt)))
	}
	lines = append(lines, "", labelStyle.Render("Notes"), notes)

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("238")).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))

	return output.WriteText(w, "%s\n", box)
}

func writeTaskListText(w io.Writer, errW io.Writer, warning, scopeSummary string, tasks []asana.Task, emptyMessage string, limit int, showAssigneeColumn bool) error {
	subtleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	scopeStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("252"))
	openStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	completedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))

	if warning != "" {
		if err := output.WriteText(errW, "%s\n", subtleStyle.Render("Note: "+warning)); err != nil {
			return err
		}
	}
	if err := output.WriteText(errW, "%s\n", scopeStyle.Render("Scope: "+scopeSummary)); err != nil {
		return err
	}
	summary := fmt.Sprintf("Showing %d task(s) (limit=%d)", len(tasks), limit)
	if err := output.WriteText(errW, "%s\n", subtleStyle.Render(summary)); err != nil {
		return err
	}
	if len(tasks) == 0 {
		return output.WriteText(w, "%s\n", subtleStyle.Render(emptyMessage))
	}

	const (
		gidWidth    = 16
		statusWidth = 9
		assigneeW   = 18
		dueWidth    = 10
		nameWidth   = 72
	)

	headerParts := []string{
		headerStyle.Width(gidWidth).Render("ID"),
		"  ",
		headerStyle.Width(statusWidth).Render("Status"),
	}
	if showAssigneeColumn {
		headerParts = append(headerParts,
			"  ",
			headerStyle.Width(assigneeW).Render("Assignee"),
		)
	}
	headerParts = append(headerParts,
		"  ",
		headerStyle.Width(dueWidth).Render("Due"),
		"  ",
		headerStyle.Width(nameWidth).Render("Name"),
	)
	header := lipgloss.JoinHorizontal(
		lipgloss.Top,
		headerParts...,
	)

	lines := []string{header}
	for _, task := range tasks {
		status := "open"
		statusRendered := openStyle.Width(statusWidth).Render(status)
		if task.Completed {
			status = "completed"
			statusRendered = completedStyle.Width(statusWidth).Render(status)
		}

		dueOn := strings.TrimSpace(task.DueOn)
		if dueOn == "" {
			dueOn = "-"
		}

		rowParts := []string{
			lipgloss.NewStyle().Width(gidWidth).Render(truncateRunes(task.GID, gidWidth)),
			"  ",
			statusRendered,
		}
		if showAssigneeColumn {
			assignee := "-"
			if task.Assignee != nil && strings.TrimSpace(task.Assignee.Name) != "" {
				assignee = task.Assignee.Name
			}
			rowParts = append(rowParts,
				"  ",
				lipgloss.NewStyle().Width(assigneeW).Render(truncateRunes(assignee, assigneeW)),
			)
		}
		rowParts = append(rowParts,
			"  ",
			lipgloss.NewStyle().Width(dueWidth).Render(truncateRunes(dueOn, dueWidth)),
			"  ",
			lipgloss.NewStyle().Width(nameWidth).Render(truncateRunes(strings.TrimSpace(task.Name), nameWidth)),
		)
		row := lipgloss.JoinHorizontal(
			lipgloss.Top,
			rowParts...,
		)
		lines = append(lines, row)
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("238")).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))

	return output.WriteText(w, "%s\n", box)
}

func runTasksSearch(cmd *cobra.Command, _ []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	selection, err := resolveWorkspaceSelection(context.Background(), s, searchWorkspace, false)
	if err != nil {
		return err
	}
	params := asana.SearchTasksParams{
		WorkspaceGID: selection.WorkspaceGID,
		Query:        strings.TrimSpace(searchQuery),
		ProjectGID:   resolveIdentifier(searchProject, asana.ResourceProject),
		Assignee:     strings.TrimSpace(searchAssignee),
		Limit:        searchLimit,
		Fields:       searchFields,
	}
	tasks, err := s.Client.SearchTasks(context.Background(), params)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return writeJSON(cmd, tasks)
	}
	workspaceLabel := selection.WorkspaceGID
	if selection.WorkspaceName != "" {
		workspaceLabel = fmt.Sprintf("%s (%s)", selection.WorkspaceName, selection.WorkspaceGID)
	}
	scopeSummary := fmt.Sprintf("workspace %s (%s, query=%q)", workspaceLabel, selection.Source, strings.TrimSpace(searchQuery))
	return writeTaskListText(cmd.OutOrStdout(), cmd.ErrOrStderr(), selection.Warning, scopeSummary, tasks, "No tasks matched search query.", searchLimit, false)
}

func openTaskInBrowser(cmd *cobra.Command, identifier string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	taskGID := resolveIdentifier(identifier, asana.ResourceTask)
	return openTaskWithSession(taskGID, s)
}

func openTaskWithSession(taskGID string, s session) error {
	task, err := s.Client.GetTask(context.Background(), taskGID, []string{"permalink_url"})
	if err != nil {
		return err
	}
	return openURL(task.PermalinkURL)
}

func resolveDate(input string, now time.Time) (string, error) {
	value := strings.ToLower(strings.TrimSpace(input))
	if value == "" {
		return "", errors.New("--due-on must not be empty")
	}
	if _, err := time.Parse("2006-01-02", value); err == nil {
		return value, nil
	}
	switch value {
	case "today":
		return now.Format("2006-01-02"), nil
	case "tomorrow":
		return now.Add(24 * time.Hour).Format("2006-01-02"), nil
	}
	if matches := regexp.MustCompile(`^\+(\d+)d$`).FindStringSubmatch(value); len(matches) == 2 {
		dayCount, err := time.ParseDuration(matches[1] + "h")
		if err != nil {
			return "", errors.New("--due-on relative day value is invalid")
		}
		return now.Add(dayCount * 24).Format("2006-01-02"), nil
	}
	weekdays := map[string]time.Weekday{
		"sunday":    time.Sunday,
		"monday":    time.Monday,
		"tuesday":   time.Tuesday,
		"wednesday": time.Wednesday,
		"thursday":  time.Thursday,
		"friday":    time.Friday,
		"saturday":  time.Saturday,
	}
	if weekday, ok := weekdays[value]; ok {
		delta := (int(weekday) - int(now.Weekday()) + 7) % 7
		if delta == 0 {
			delta = 7
		}
		return now.AddDate(0, 0, delta).Format("2006-01-02"), nil
	}
	return "", errors.New("--due-on must be YYYY-MM-DD, today, tomorrow, weekday name, or +Nd")
}

func editTaskComment(ctx context.Context, client *asana.Client, taskGID string) (string, error) {
	if !canUseInteractivePrompt() {
		return "", errors.New("comment body is required in non-interactive mode (--body)")
	}
	task, err := client.GetTask(ctx, taskGID, []string{"name", "notes"})
	if err != nil {
		return "", err
	}
	stories, _ := client.ListTaskStories(ctx, taskGID, 5)

	initial := bytes.NewBufferString("\n")
	initial.WriteString("# Write your comment above this line.\n")
	initial.WriteString("#\n")
	initial.WriteString("# Task: " + task.Name + "\n")
	if strings.TrimSpace(task.Notes) != "" {
		initial.WriteString("# Notes:\n")
		for _, line := range strings.Split(task.Notes, "\n") {
			initial.WriteString("# " + line + "\n")
		}
	}
	if len(stories) > 0 {
		initial.WriteString("# Recent comments:\n")
		for _, story := range stories {
			if strings.TrimSpace(story.Text) == "" {
				continue
			}
			author := story.CreatedBy.Name
			if author == "" {
				author = "unknown"
			}
			initial.WriteString(fmt.Sprintf("# - %s: %s\n", author, strings.ReplaceAll(story.Text, "\n", " ")))
		}
	}

	editor := strings.TrimSpace(os.Getenv("EDITOR"))
	if editor == "" {
		editor = "vi"
	}
	tmpDir := os.TempDir()
	path := filepath.Join(tmpDir, "asana-comment.txt")
	if err := os.WriteFile(path, initial.Bytes(), 0o600); err != nil {
		return "", err
	}
	defer os.Remove(path)

	edit := exec.Command(editor, path)
	edit.Stdin = os.Stdin
	edit.Stdout = os.Stdout
	edit.Stderr = os.Stderr
	if err := edit.Run(); err != nil {
		return "", err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	lines := strings.Split(string(content), "\n")
	bodyLines := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		bodyLines = append(bodyLines, line)
	}
	return strings.TrimSpace(strings.Join(bodyLines, "\n")), nil
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	if limit <= 1 {
		return string(runes[:limit])
	}
	return string(runes[:limit-1]) + "…"
}

func ensureField(fields []string, field string) []string {
	for _, existing := range fields {
		if existing == field {
			return fields
		}
	}
	return append(fields, field)
}
