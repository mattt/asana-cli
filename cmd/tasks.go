package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mattt/asana-cli/internal/asana"
	"github.com/mattt/asana-cli/internal/output"
	"github.com/spf13/cobra"
)

var tasksCmd = &cobra.Command{
	Use:   "tasks",
	Short: "Manage tasks",
}

var tasksListCmd = &cobra.Command{
	Use:   "list",
	Short: "List tasks",
	RunE:  runTasksList,
}

var tasksGetCmd = &cobra.Command{
	Use:   "get <task-gid>",
	Short: "Get task details",
	Args:  cobra.ExactArgs(1),
	RunE:  runTasksGet,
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

	tasksListCmd.Flags().StringVar(&listWorkspace, "workspace", "", "Workspace GID")
	tasksListCmd.Flags().StringVar(&listAssignee, "assignee", "me", "Assignee (e.g. me or user gid)")
	tasksListCmd.Flags().StringVar(&listCompleted, "completed-since", "now", "Show tasks completed since timestamp or 'now'")
	tasksListCmd.Flags().IntVar(&listLimit, "limit", 20, "Maximum tasks to return")
	tasksListCmd.Flags().StringSliceVar(&listFields, "fields", []string{"gid", "name", "completed", "due_on"}, "Task fields to fetch")

	tasksGetCmd.Flags().StringSliceVar(&getFields, "fields", []string{"gid", "name", "notes", "completed", "due_on", "resource_subtype"}, "Task fields to fetch")

	tasksCreateCmd.Flags().StringVar(&createName, "name", "", "Task name")
	tasksCreateCmd.Flags().StringVar(&createNotes, "notes", "", "Task notes")
	tasksCreateCmd.Flags().StringVar(&createWorkspace, "workspace", "", "Workspace GID")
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
	params := asana.ListTasksParams{
		WorkspaceGID: chooseWorkspace(listWorkspace, s.Config.DefaultWorkspaceGID),
		Assignee:     listAssignee,
		Completed:    listCompleted,
		Limit:        listLimit,
		Fields:       listFields,
	}
	tasks, err := s.Client.ListTasks(context.Background(), params)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), tasks)
	}
	for _, task := range tasks {
		status := "open"
		if task.Completed {
			status = "completed"
		}
		if err := output.WriteText(cmd.OutOrStdout(), "%s\t%s\t%s\t%s\n", task.GID, status, task.DueOn, task.Name); err != nil {
			return err
		}
	}
	return nil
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
	return output.WriteText(cmd.OutOrStdout(), "gid: %s\nname: %s\ncompleted: %t\ndue_on: %s\nnotes: %s\n", task.GID, task.Name, task.Completed, task.DueOn, task.Notes)
}

func runTasksCreate(cmd *cobra.Command, _ []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	workspace := chooseWorkspace(createWorkspace, s.Config.DefaultWorkspaceGID)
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

func chooseWorkspace(flagValue, configuredValue string) string {
	if flagValue != "" {
		return flagValue
	}
	return configuredValue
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
