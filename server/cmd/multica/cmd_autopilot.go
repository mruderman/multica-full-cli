package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

var autopilotCmd = &cobra.Command{
	Use:   "autopilot",
	Short: "Manage autopilots and triggers",
}

var autopilotListCmd = &cobra.Command{
	Use:   "list",
	Short: "List autopilots",
	RunE:  runAutopilotList,
}

var autopilotGetCmd = &cobra.Command{
	Use:   "get <autopilot-id>",
	Short: "Get an autopilot and its triggers",
	Args:  exactArgs(1),
	RunE:  runAutopilotGet,
}

var autopilotCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an autopilot",
	RunE:  runAutopilotCreate,
}

var autopilotUpdateCmd = &cobra.Command{
	Use:   "update <autopilot-id>",
	Short: "Update an autopilot",
	Args:  exactArgs(1),
	RunE:  runAutopilotUpdate,
}

var autopilotDeleteCmd = &cobra.Command{
	Use:   "delete <autopilot-id>",
	Short: "Delete an autopilot",
	Args:  exactArgs(1),
	RunE:  runAutopilotDelete,
}

var autopilotTriggerCmd = &cobra.Command{
	Use:   "trigger <autopilot-id>",
	Short: "Manually trigger an autopilot",
	Args:  exactArgs(1),
	RunE:  runAutopilotTrigger,
}

var autopilotRunsCmd = &cobra.Command{
	Use:   "runs <autopilot-id>",
	Short: "List autopilot runs",
	Args:  exactArgs(1),
	RunE:  runAutopilotRuns,
}

var autopilotTriggersCmd = &cobra.Command{
	Use:   "triggers",
	Short: "Manage autopilot triggers",
}

var autopilotTriggersCreateCmd = &cobra.Command{
	Use:   "create <autopilot-id>",
	Short: "Create an autopilot trigger",
	Args:  exactArgs(1),
	RunE:  runAutopilotTriggerCreate,
}

var autopilotTriggersUpdateCmd = &cobra.Command{
	Use:   "update <autopilot-id> <trigger-id>",
	Short: "Update an autopilot trigger",
	Args:  exactArgs(2),
	RunE:  runAutopilotTriggerUpdate,
}

var autopilotTriggersDeleteCmd = &cobra.Command{
	Use:   "delete <autopilot-id> <trigger-id>",
	Short: "Delete an autopilot trigger",
	Args:  exactArgs(2),
	RunE:  runAutopilotTriggerDelete,
}

func init() {
	autopilotCmd.AddCommand(autopilotListCmd)
	autopilotCmd.AddCommand(autopilotGetCmd)
	autopilotCmd.AddCommand(autopilotCreateCmd)
	autopilotCmd.AddCommand(autopilotUpdateCmd)
	autopilotCmd.AddCommand(autopilotDeleteCmd)
	autopilotCmd.AddCommand(autopilotTriggerCmd)
	autopilotCmd.AddCommand(autopilotRunsCmd)
	autopilotCmd.AddCommand(autopilotTriggersCmd)

	autopilotTriggersCmd.AddCommand(autopilotTriggersCreateCmd)
	autopilotTriggersCmd.AddCommand(autopilotTriggersUpdateCmd)
	autopilotTriggersCmd.AddCommand(autopilotTriggersDeleteCmd)

	autopilotListCmd.Flags().String("status", "", "Optional autopilot status filter")
	autopilotListCmd.Flags().String("output", "table", "Output format: table or json")
	autopilotGetCmd.Flags().String("output", "json", "Output format: table or json")

	addAutopilotFields(autopilotCreateCmd, true)
	addAutopilotFields(autopilotUpdateCmd, false)

	autopilotDeleteCmd.Flags().String("output", "json", "Output format: table or json")
	autopilotTriggerCmd.Flags().String("output", "json", "Output format: table or json")

	autopilotRunsCmd.Flags().Int("limit", 20, "Maximum runs to return")
	autopilotRunsCmd.Flags().Int("offset", 0, "Number of runs to skip")
	autopilotRunsCmd.Flags().String("output", "table", "Output format: table or json")

	addAutopilotTriggerFields(autopilotTriggersCreateCmd, true)
	addAutopilotTriggerFields(autopilotTriggersUpdateCmd, false)
}

func addAutopilotFields(cmd *cobra.Command, required bool) {
	cmd.Flags().String("title", "", "Autopilot title")
	cmd.Flags().String("description", "", "Autopilot description")
	cmd.Flags().String("assignee-id", "", "Assigned agent ID")
	cmd.Flags().String("project-id", "", "Optional project ID")
	cmd.Flags().String("priority", "", "Priority (defaults to none)")
	cmd.Flags().String("status", "", "Autopilot status")
	cmd.Flags().String("execution-mode", "", "Execution mode: create_issue or run_only")
	cmd.Flags().String("issue-title-template", "", "Optional issue title template")
	cmd.Flags().String("output", "json", "Output format: table or json")
	if required {
		cmd.MarkFlagRequired("title")
		cmd.MarkFlagRequired("assignee-id")
		cmd.MarkFlagRequired("execution-mode")
	}
}

func addAutopilotTriggerFields(cmd *cobra.Command, required bool) {
	cmd.Flags().String("kind", "", "Trigger kind: schedule, webhook, or api")
	cmd.Flags().String("cron-expression", "", "Cron expression for schedule triggers")
	cmd.Flags().String("timezone", "", "IANA timezone for schedule triggers")
	cmd.Flags().String("label", "", "Optional trigger label")
	cmd.Flags().Bool("enabled", false, "Whether the trigger is enabled")
	cmd.Flags().String("output", "json", "Output format: table or json")
	if required {
		cmd.MarkFlagRequired("kind")
	}
}

func runAutopilotList(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	path := "/api/autopilots"
	if status, _ := cmd.Flags().GetString("status"); status != "" {
		path += "?status=" + url.QueryEscape(status)
	}

	var result map[string]any
	if err := client.GetJSON(ctx, path, &result); err != nil {
		return fmt.Errorf("list autopilots: %w", err)
	}
	if outputFormat(cmd) == "json" {
		return cli.PrintJSON(os.Stdout, result)
	}

	rows := make([][]string, 0)
	for _, autopilot := range mapSliceVal(result, "autopilots") {
		rows = append(rows, []string{
			strVal(autopilot, "id"),
			truncateText(strVal(autopilot, "title"), 28),
			strVal(autopilot, "assignee_id"),
			strVal(autopilot, "status"),
			strVal(autopilot, "execution_mode"),
			strVal(autopilot, "priority"),
		})
	}
	cli.PrintTable(os.Stdout, []string{"ID", "TITLE", "ASSIGNEE", "STATUS", "MODE", "PRIORITY"}, rows)
	return nil
}

func runAutopilotGet(cmd *cobra.Command, args []string) error {
	return runAutopilotGetJSON(cmd, "/api/autopilots/"+args[0], "get autopilot")
}

func runAutopilotCreate(cmd *cobra.Command, _ []string) error {
	body, err := autopilotBody(cmd, false)
	if err != nil {
		return err
	}
	return runAutopilotWrite(cmd, "", body, "create")
}

func runAutopilotUpdate(cmd *cobra.Command, args []string) error {
	body, err := autopilotBody(cmd, true)
	if err != nil {
		return err
	}
	if len(body) == 0 {
		return fmt.Errorf("at least one field must be provided")
	}
	return runAutopilotWrite(cmd, args[0], body, "update")
}

func runAutopilotDelete(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.DeleteJSON(ctx, "/api/autopilots/"+args[0]); err != nil {
		return fmt.Errorf("delete autopilot: %w", err)
	}
	fmt.Fprintf(os.Stderr, "Autopilot %s deleted.\n", truncateID(args[0]))
	return nil
}

func runAutopilotTrigger(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/autopilots/"+args[0]+"/trigger", map[string]any{}, &result); err != nil {
		return fmt.Errorf("trigger autopilot: %w", err)
	}
	fmt.Fprintf(os.Stderr, "Autopilot %s triggered.\n", truncateID(args[0]))
	if outputFormat(cmd) == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runAutopilotRuns(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	params := url.Values{}
	if limit, _ := cmd.Flags().GetInt("limit"); limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", limit))
	}
	if offset, _ := cmd.Flags().GetInt("offset"); offset >= 0 {
		params.Set("offset", fmt.Sprintf("%d", offset))
	}
	path := "/api/autopilots/" + args[0] + "/runs"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var result map[string]any
	if err := client.GetJSON(ctx, path, &result); err != nil {
		return fmt.Errorf("list autopilot runs: %w", err)
	}
	if outputFormat(cmd) == "json" {
		return cli.PrintJSON(os.Stdout, result)
	}

	rows := make([][]string, 0)
	for _, run := range mapSliceVal(result, "runs") {
		rows = append(rows, []string{
			strVal(run, "id"),
			strVal(run, "source"),
			strVal(run, "status"),
			strVal(run, "issue_id"),
			strVal(run, "task_id"),
			compactTimestamp(strVal(run, "triggered_at")),
		})
	}
	cli.PrintTable(os.Stdout, []string{"ID", "SOURCE", "STATUS", "ISSUE ID", "TASK ID", "TRIGGERED"}, rows)
	return nil
}

func runAutopilotTriggerCreate(cmd *cobra.Command, args []string) error {
	body := autopilotTriggerBody(cmd, false)
	if len(body) == 0 {
		return fmt.Errorf("at least one trigger field must be provided")
	}
	return runAutopilotTriggerWrite(cmd, args[0], "", body, "create")
}

func runAutopilotTriggerUpdate(cmd *cobra.Command, args []string) error {
	body := autopilotTriggerBody(cmd, true)
	if len(body) == 0 {
		return fmt.Errorf("at least one trigger field must be provided")
	}
	return runAutopilotTriggerWrite(cmd, args[0], args[1], body, "update")
}

func runAutopilotTriggerDelete(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	path := "/api/autopilots/" + args[0] + "/triggers/" + args[1]
	if err := client.DeleteJSON(ctx, path); err != nil {
		return fmt.Errorf("delete autopilot trigger: %w", err)
	}
	fmt.Fprintf(os.Stderr, "Trigger %s deleted.\n", truncateID(args[1]))
	return nil
}

func autopilotBody(cmd *cobra.Command, partial bool) (map[string]any, error) {
	body := map[string]any{}
	addStringFlag(body, cmd, "title", "title", partial, false)
	addNullableStringFlag(body, cmd, "description", "description", partial)
	addStringFlag(body, cmd, "assignee-id", "assignee_id", partial, false)
	addNullableStringFlag(body, cmd, "project-id", "project_id", partial)
	addStringFlag(body, cmd, "priority", "priority", partial, false)
	addStringFlag(body, cmd, "status", "status", partial, false)
	addStringFlag(body, cmd, "execution-mode", "execution_mode", partial, false)
	addNullableStringFlag(body, cmd, "issue-title-template", "issue_title_template", partial)
	return body, nil
}

func autopilotTriggerBody(cmd *cobra.Command, partial bool) map[string]any {
	body := map[string]any{}
	addStringFlag(body, cmd, "kind", "kind", partial, false)
	addNullableStringFlag(body, cmd, "cron-expression", "cron_expression", partial)
	addNullableStringFlag(body, cmd, "timezone", "timezone", partial)
	addNullableStringFlag(body, cmd, "label", "label", partial)
	if !partial || cmd.Flags().Changed("enabled") {
		enabled, _ := cmd.Flags().GetBool("enabled")
		body["enabled"] = enabled
	}
	return body
}

func runAutopilotWrite(cmd *cobra.Command, id string, body map[string]any, mode string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var (
		result  map[string]any
		callErr error
	)
	if mode == "create" {
		callErr = client.PostJSON(ctx, "/api/autopilots", body, &result)
	} else {
		callErr = client.PatchJSON(ctx, "/api/autopilots/"+id, body, &result)
	}
	if callErr != nil {
		return fmt.Errorf("%s autopilot: %w", mode, callErr)
	}
	fmt.Fprintf(os.Stderr, "Autopilot %s.\n", map[string]string{"create": "created", "update": "updated"}[mode])
	if outputFormat(cmd) == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runAutopilotTriggerWrite(cmd *cobra.Command, autopilotID, triggerID string, body map[string]any, mode string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	path := "/api/autopilots/" + autopilotID + "/triggers"
	var (
		result  map[string]any
		callErr error
	)
	if mode == "update" {
		path += "/" + triggerID
		callErr = client.PatchJSON(ctx, path, body, &result)
	} else {
		callErr = client.PostJSON(ctx, path, body, &result)
	}
	if callErr != nil {
		return fmt.Errorf("%s autopilot trigger: %w", mode, callErr)
	}
	fmt.Fprintf(os.Stderr, "Autopilot trigger %s.\n", map[string]string{"create": "created", "update": "updated"}[mode])
	if outputFormat(cmd) == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runAutopilotGetJSON(cmd *cobra.Command, path, action string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.GetJSON(ctx, path, &result); err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	if outputFormat(cmd) == "table" {
		autopilot := map[string]any{}
		if raw, ok := result["autopilot"].(map[string]any); ok {
			autopilot = raw
		}
		cli.PrintTable(os.Stdout, []string{"FIELD", "VALUE"}, [][]string{
			{"id", strVal(autopilot, "id")},
			{"title", strVal(autopilot, "title")},
			{"status", strVal(autopilot, "status")},
			{"assignee_id", strVal(autopilot, "assignee_id")},
			{"execution_mode", strVal(autopilot, "execution_mode")},
		})
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func addStringFlag(body map[string]any, cmd *cobra.Command, flagName, key string, partial, allowEmpty bool) {
	if !partial || cmd.Flags().Changed(flagName) {
		value, _ := cmd.Flags().GetString(flagName)
		if value != "" || allowEmpty {
			body[key] = value
		}
	}
}

func addNullableStringFlag(body map[string]any, cmd *cobra.Command, flagName, key string, partial bool) {
	if !partial || cmd.Flags().Changed(flagName) {
		value, _ := cmd.Flags().GetString(flagName)
		if value == "" {
			body[key] = nil
		} else {
			body[key] = value
		}
	}
}
