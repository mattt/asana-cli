package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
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
	Use:   "get <task-gid>",
	Short: "Get task details",
	Aliases: []string{
		"view",
		"show",
	},
	Args: cobra.ExactArgs(1),
	RunE: runTasksGet,
}

var tasksCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a task",
	RunE:  runTasksCreate,
}

var tasksUpdateCmd = &cobra.Command{
	Use:   "update <task-gid>",
	Short: "Update a task",
	Args:  cobra.ExactArgs(1),
	RunE:  runTasksUpdate,
}

var tasksCommentCmd = &cobra.Command{
	Use:   "comment <task-gid>",
	Short: "Add a task comment",
	Args:  cobra.ExactArgs(1),
	RunE:  runTasksComment,
}

var tasksSetDueCmd = &cobra.Command{
	Use:   "set-due <task-gid> --due-on YYYY-MM-DD",
	Short: "Set task due date",
	Args:  cobra.ExactArgs(1),
	RunE:  runTasksSetDue,
}

var tasksCompleteCmd = &cobra.Command{
	Use:   "complete <task-gid>",
	Short: "Set completed state",
	Args:  cobra.ExactArgs(1),
	RunE:  runTasksComplete,
}

var (
	listWorkspace string
	listProject   string
	listAssignee  string
	listCompleted string
	listLimit     int
	listFields    []string

	getFields []string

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

	commentText string

	setDueOn string

	completeValue bool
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
	)

	tasksListCmd.Flags().StringVar(&listWorkspace, "workspace", "", "Workspace GID or exact name")
	tasksListCmd.Flags().StringVar(&listProject, "project", "", "Project GID")
	tasksListCmd.Flags().StringVar(&listAssignee, "assignee", "", "Assignee filter (e.g. me or user gid)")
	tasksListCmd.Flags().StringVar(&listCompleted, "completed-since", "now", "Show tasks completed since timestamp or 'now'")
	tasksListCmd.Flags().IntVar(&listLimit, "limit", 20, "Maximum tasks to return")
	tasksListCmd.Flags().StringSliceVar(&listFields, "fields", []string{"gid", "name", "completed", "due_on"}, "Task fields to fetch")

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

	tasksCommentCmd.Flags().StringVar(&commentText, "text", "", "Comment text")
	tasksCommentCmd.MarkFlagRequired("text")

	tasksSetDueCmd.Flags().StringVar(&setDueOn, "due-on", "", "Due date in YYYY-MM-DD")
	tasksSetDueCmd.MarkFlagRequired("due-on")

	tasksCompleteCmd.Flags().BoolVar(&completeValue, "completed", true, "Completed state")
}

func runTasksList(cmd *cobra.Command, _ []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}

	projectGID := strings.TrimSpace(listProject)
	if projectGID != "" && strings.TrimSpace(listWorkspace) != "" {
		return errors.New("--project cannot be combined with --workspace")
	}
	if projectGID != "" && strings.TrimSpace(listAssignee) != "" {
		return errors.New("--project cannot be combined with --assignee")
	}

	preferMyTasks := strings.TrimSpace(listWorkspace) == "" && strings.TrimSpace(listAssignee) == ""

	selection := workspaceSelection{}
	if projectGID != "" {
		selection.Source = "project"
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
		}
		tasks, err = s.Client.ListTasks(context.Background(), params)
		if err != nil {
			return err
		}
	} else if selection.Source == "my-tasks" && selection.UserTaskListID != "" {
		tasks, err = s.Client.ListUserTaskListTasks(context.Background(), selection.UserTaskListID, listLimit, listCompleted, listFields)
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
		}
		tasks, err = s.Client.ListTasks(context.Background(), params)
		if err != nil {
			return err
		}
	}
	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), tasks)
	}
	scopeSummary := ""
	emptyMessage := ""
	if selection.Source == "project" {
		scopeSummary = fmt.Sprintf("project %s (completed-since=%s)", projectGID, listCompleted)
		emptyMessage = fmt.Sprintf("No tasks found in project %s (completed-since=%s).", projectGID, listCompleted)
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
	return writeTaskListText(cmd.OutOrStdout(), selection.Warning, scopeSummary, tasks, emptyMessage, listLimit, showAssigneeColumn)
}

func runTasksGet(cmd *cobra.Command, args []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	task, err := s.Client.GetTask(context.Background(), args[0], getFields)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), task)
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
	if createDueOn != "" && !isISODate(createDueOn) {
		return errors.New("--due-on must be YYYY-MM-DD")
	}

	input := asana.CreateTaskInput{
		Name:         createName,
		Notes:        createNotes,
		WorkspaceGID: workspace,
		ProjectGID:   createProject,
		Assignee:     createAssignee,
		DueOn:        createDueOn,
	}
	task, err := s.Client.CreateTask(context.Background(), input)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), task)
	}
	return output.WriteText(cmd.OutOrStdout(), "Created task %s: %s\n", task.GID, task.Name)
}

func runTasksUpdate(cmd *cobra.Command, args []string) error {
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
		if !isISODate(updateDueOn) {
			return errors.New("--due-on must be YYYY-MM-DD")
		}
		input.DueOn = &updateDueOn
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

	task, err := s.Client.UpdateTask(context.Background(), args[0], input)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), task)
	}
	return output.WriteText(cmd.OutOrStdout(), "Updated task %s.\n", task.GID)
}

func runTasksComment(cmd *cobra.Command, args []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	if strings.TrimSpace(commentText) == "" {
		return errors.New("--text cannot be empty")
	}
	if err := s.Client.AddComment(context.Background(), args[0], commentText); err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), map[string]any{"ok": true, "task_gid": args[0]})
	}
	return output.WriteText(cmd.OutOrStdout(), "Added comment to task %s.\n", args[0])
}

func runTasksSetDue(cmd *cobra.Command, args []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	if !isISODate(setDueOn) {
		return errors.New("--due-on must be YYYY-MM-DD")
	}
	input := asana.UpdateTaskInput{DueOn: &setDueOn}
	task, err := s.Client.UpdateTask(context.Background(), args[0], input)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), task)
	}
	return output.WriteText(cmd.OutOrStdout(), "Set due date for task %s to %s.\n", task.GID, setDueOn)
}

func runTasksComplete(cmd *cobra.Command, args []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	input := asana.UpdateTaskInput{Completed: &completeValue}
	task, err := s.Client.UpdateTask(context.Background(), args[0], input)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), task)
	}
	return output.WriteText(cmd.OutOrStdout(), "Set completed=%t for task %s.\n", completeValue, task.GID)
}

func isISODate(value string) bool {
	_, err := time.Parse("2006-01-02", value)
	return err == nil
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

func writeTaskListText(w io.Writer, warning, scopeSummary string, tasks []asana.Task, emptyMessage string, limit int, showAssigneeColumn bool) error {
	subtleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	scopeStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("252"))
	openStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	completedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))

	if warning != "" {
		if err := output.WriteText(w, "%s\n", subtleStyle.Render("Note: "+warning)); err != nil {
			return err
		}
	}
	if err := output.WriteText(w, "%s\n", scopeStyle.Render("Scope: "+scopeSummary)); err != nil {
		return err
	}
	summary := fmt.Sprintf("Showing %d task(s) (limit=%d)", len(tasks), limit)
	if err := output.WriteText(w, "%s\n", subtleStyle.Render(summary)); err != nil {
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
