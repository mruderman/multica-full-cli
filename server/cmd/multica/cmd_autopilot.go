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

// ---------------------------------------------------------------------------
// Top-level autopilot commands
// ---------------------------------------------------------------------------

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
	Use:   "get <id>",
	Short: "Get autopilot details (includes triggers)",
	Args:  exactArgs(1),
	RunE:  runAutopilotGet,
}

var autopilotCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new autopilot",
	RunE:  runAutopilotCreate,
}

var autopilotUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update an autopilot",
	Args:  exactArgs(1),
	RunE:  runAutopilotUpdate,
}

var autopilotDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete an autopilot",
	Args:  exactArgs(1),
	RunE:  runAutopilotDelete,
}

var autopilotFireCmd = &cobra.Command{
	Use:   "fire <id>",
	Short: "Manually trigger an autopilot",
	Args:  exactArgs(1),
	RunE:  runAutopilotFire,
}

var autopilotRunsCmd = &cobra.Command{
	Use:   "runs <id>",
	Short: "List autopilot runs",
	Args:  exactArgs(1),
	RunE:  runAutopilotRuns,
}

// ---------------------------------------------------------------------------
// Nested trigger subcommands: multica autopilot trigger {create,update,delete}
// ---------------------------------------------------------------------------

var autopilotTriggerCmd = &cobra.Command{
	Use:   "trigger",
	Short: "Manage autopilot triggers",
}

var autopilotTriggerCreateCmd = &cobra.Command{
	Use:   "create <autopilot-id>",
	Short: "Create a trigger for an autopilot",
	Args:  exactArgs(1),
	RunE:  runAutopilotTriggerCreate,
}

var autopilotTriggerUpdateCmd = &cobra.Command{
	Use:   "update <autopilot-id> <trigger-id>",
	Short: "Update an autopilot trigger",
	Args:  exactArgs(2),
	RunE:  runAutopilotTriggerUpdate,
}

var autopilotTriggerDeleteCmd = &cobra.Command{
	Use:   "delete <autopilot-id> <trigger-id>",
	Short: "Delete an autopilot trigger",
	Args:  exactArgs(2),
	RunE:  runAutopilotTriggerDelete,
}

var validExecutionModes = []string{"create_issue", "run_only"}

func init() {
	// Top-level subcommands
	autopilotCmd.AddCommand(autopilotListCmd)
	autopilotCmd.AddCommand(autopilotGetCmd)
	autopilotCmd.AddCommand(autopilotCreateCmd)
	autopilotCmd.AddCommand(autopilotUpdateCmd)
	autopilotCmd.AddCommand(autopilotDeleteCmd)
	autopilotCmd.AddCommand(autopilotFireCmd)
	autopilotCmd.AddCommand(autopilotRunsCmd)
	autopilotCmd.AddCommand(autopilotTriggerCmd)

	// Nested trigger subcommands
	autopilotTriggerCmd.AddCommand(autopilotTriggerCreateCmd)
	autopilotTriggerCmd.AddCommand(autopilotTriggerUpdateCmd)
	autopilotTriggerCmd.AddCommand(autopilotTriggerDeleteCmd)

	// autopilot list
	autopilotListCmd.Flags().String("status", "", "Filter by status")
	autopilotListCmd.Flags().String("output", "table", "Output format: table or json")

	// autopilot get
	autopilotGetCmd.Flags().String("output", "json", "Output format: table or json")

	// autopilot create
	autopilotCreateCmd.Flags().String("title", "", "Autopilot title (required)")
	autopilotCreateCmd.Flags().String("assignee", "", "Assignee name — agent or member (required)")
	autopilotCreateCmd.Flags().String("execution-mode", "", "Execution mode: create_issue or run_only (required)")
	autopilotCreateCmd.Flags().String("description", "", "Autopilot description")
	autopilotCreateCmd.Flags().String("project", "", "Project ID")
	autopilotCreateCmd.Flags().String("priority", "", "Priority")
	autopilotCreateCmd.Flags().String("issue-title-template", "", "Issue title template")
	autopilotCreateCmd.Flags().String("output", "json", "Output format: table or json")

	// autopilot update
	autopilotUpdateCmd.Flags().String("title", "", "New title")
	autopilotUpdateCmd.Flags().String("description", "", "New description")
	autopilotUpdateCmd.Flags().String("assignee", "", "New assignee name")
	autopilotUpdateCmd.Flags().String("project", "", "Project ID")
	autopilotUpdateCmd.Flags().String("priority", "", "New priority")
	autopilotUpdateCmd.Flags().String("status", "", "New status")
	autopilotUpdateCmd.Flags().String("execution-mode", "", "New execution mode: create_issue or run_only")
	autopilotUpdateCmd.Flags().String("issue-title-template", "", "New issue title template")
	autopilotUpdateCmd.Flags().String("output", "json", "Output format: table or json")

	// autopilot fire
	autopilotFireCmd.Flags().String("output", "json", "Output format: table or json")

	// autopilot runs
	autopilotRunsCmd.Flags().Int("limit", 20, "Maximum number of runs to return")
	autopilotRunsCmd.Flags().Int("offset", 0, "Number of runs to skip")
	autopilotRunsCmd.Flags().String("output", "table", "Output format: table or json")

	// autopilot trigger create
	autopilotTriggerCreateCmd.Flags().String("kind", "", "Trigger kind: schedule, webhook, or api (required)")
	autopilotTriggerCreateCmd.Flags().String("cron", "", "Cron expression (required for schedule kind)")
	autopilotTriggerCreateCmd.Flags().String("timezone", "", "Timezone for cron schedule")
	autopilotTriggerCreateCmd.Flags().String("label", "", "Trigger label")
	autopilotTriggerCreateCmd.Flags().String("output", "json", "Output format: table or json")

	// autopilot trigger update
	autopilotTriggerUpdateCmd.Flags().String("enabled", "", "Enable or disable: true or false")
	autopilotTriggerUpdateCmd.Flags().String("cron", "", "New cron expression")
	autopilotTriggerUpdateCmd.Flags().String("timezone", "", "New timezone")
	autopilotTriggerUpdateCmd.Flags().String("label", "", "New label")
	autopilotTriggerUpdateCmd.Flags().String("output", "json", "Output format: table or json")
}

// ---------------------------------------------------------------------------
// Autopilot handlers
// ---------------------------------------------------------------------------

func runAutopilotList(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	params := url.Values{}
	if v, _ := cmd.Flags().GetString("status"); v != "" {
		params.Set("status", v)
	}

	path := "/api/autopilots"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var result map[string]any
	if err := client.GetJSON(ctx, path, &result); err != nil {
		return fmt.Errorf("list autopilots: %w", err)
	}

	autopilots, _ := result["autopilots"].([]any)

	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, autopilots)
	}

	headers := []string{"ID", "TITLE", "STATUS", "EXECUTION MODE", "ASSIGNEE", "LAST RUN"}
	rows := make([][]string, 0, len(autopilots))
	for _, raw := range autopilots {
		a, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		lastRun := strVal(a, "last_run_at")
		if len(lastRun) >= 16 {
			lastRun = lastRun[:16]
		}
		rows = append(rows, []string{
			truncateID(strVal(a, "id")),
			strVal(a, "title"),
			strVal(a, "status"),
			strVal(a, "execution_mode"),
			truncateID(strVal(a, "assignee_id")),
			lastRun,
		})
	}
	cli.PrintTable(os.Stdout, headers, rows)
	return nil
}

func runAutopilotGet(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.GetJSON(ctx, "/api/autopilots/"+args[0], &result); err != nil {
		return fmt.Errorf("get autopilot: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		a, _ := result["autopilot"].(map[string]any)
		if a == nil {
			a = result
		}
		headers := []string{"ID", "TITLE", "STATUS", "EXECUTION MODE", "DESCRIPTION"}
		rows := [][]string{{
			truncateID(strVal(a, "id")),
			strVal(a, "title"),
			strVal(a, "status"),
			strVal(a, "execution_mode"),
			strVal(a, "description"),
		}}
		cli.PrintTable(os.Stdout, headers, rows)
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runAutopilotCreate(cmd *cobra.Command, _ []string) error {
	title, _ := cmd.Flags().GetString("title")
	if title == "" {
		return fmt.Errorf("--title is required")
	}
	assigneeName, _ := cmd.Flags().GetString("assignee")
	if assigneeName == "" {
		return fmt.Errorf("--assignee is required")
	}
	execMode, _ := cmd.Flags().GetString("execution-mode")
	if execMode == "" {
		return fmt.Errorf("--execution-mode is required (create_issue or run_only)")
	}

	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	_, assigneeID, resolveErr := resolveAssignee(ctx, client, assigneeName)
	if resolveErr != nil {
		return fmt.Errorf("resolve assignee: %w", resolveErr)
	}

	body := map[string]any{
		"title":          title,
		"assignee_id":    assigneeID,
		"execution_mode": execMode,
	}
	if v, _ := cmd.Flags().GetString("description"); v != "" {
		body["description"] = v
	}
	if v, _ := cmd.Flags().GetString("project"); v != "" {
		body["project_id"] = v
	}
	if v, _ := cmd.Flags().GetString("priority"); v != "" {
		body["priority"] = v
	}
	if v, _ := cmd.Flags().GetString("issue-title-template"); v != "" {
		body["issue_title_template"] = v
	}

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/autopilots", body, &result); err != nil {
		return fmt.Errorf("create autopilot: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Autopilot created.\n")

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		headers := []string{"ID", "TITLE", "STATUS"}
		rows := [][]string{{
			truncateID(strVal(result, "id")),
			strVal(result, "title"),
			strVal(result, "status"),
		}}
		cli.PrintTable(os.Stdout, headers, rows)
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runAutopilotUpdate(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	body := map[string]any{}
	if cmd.Flags().Changed("title") {
		v, _ := cmd.Flags().GetString("title")
		body["title"] = v
	}
	if cmd.Flags().Changed("description") {
		v, _ := cmd.Flags().GetString("description")
		body["description"] = v
	}
	if cmd.Flags().Changed("assignee") {
		v, _ := cmd.Flags().GetString("assignee")
		_, aID, resolveErr := resolveAssignee(ctx, client, v)
		if resolveErr != nil {
			return fmt.Errorf("resolve assignee: %w", resolveErr)
		}
		body["assignee_id"] = aID
	}
	if cmd.Flags().Changed("project") {
		v, _ := cmd.Flags().GetString("project")
		body["project_id"] = v
	}
	if cmd.Flags().Changed("priority") {
		v, _ := cmd.Flags().GetString("priority")
		body["priority"] = v
	}
	if cmd.Flags().Changed("status") {
		v, _ := cmd.Flags().GetString("status")
		body["status"] = v
	}
	if cmd.Flags().Changed("execution-mode") {
		v, _ := cmd.Flags().GetString("execution-mode")
		body["execution_mode"] = v
	}
	if cmd.Flags().Changed("issue-title-template") {
		v, _ := cmd.Flags().GetString("issue-title-template")
		body["issue_title_template"] = v
	}

	if len(body) == 0 {
		return fmt.Errorf("no fields to update; use flags like --title, --status, --assignee, --execution-mode")
	}

	var result map[string]any
	if err := client.PatchJSON(ctx, "/api/autopilots/"+args[0], body, &result); err != nil {
		return fmt.Errorf("update autopilot: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Autopilot %s updated.\n", truncateID(args[0]))

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		headers := []string{"ID", "TITLE", "STATUS"}
		rows := [][]string{{
			truncateID(strVal(result, "id")),
			strVal(result, "title"),
			strVal(result, "status"),
		}}
		cli.PrintTable(os.Stdout, headers, rows)
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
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

func runAutopilotFire(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/autopilots/"+args[0]+"/trigger", nil, &result); err != nil {
		return fmt.Errorf("trigger autopilot: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Autopilot %s triggered.\n", truncateID(args[0]))

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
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
	if v, _ := cmd.Flags().GetInt("limit"); v > 0 {
		params.Set("limit", fmt.Sprintf("%d", v))
	}
	if v, _ := cmd.Flags().GetInt("offset"); v > 0 {
		params.Set("offset", fmt.Sprintf("%d", v))
	}

	path := "/api/autopilots/" + args[0] + "/runs"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var result map[string]any
	if err := client.GetJSON(ctx, path, &result); err != nil {
		return fmt.Errorf("list autopilot runs: %w", err)
	}

	runs, _ := result["runs"].([]any)

	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, result)
	}

	headers := []string{"ID", "SOURCE", "STATUS", "ISSUE", "TRIGGERED AT", "COMPLETED AT"}
	rows := make([][]string, 0, len(runs))
	for _, raw := range runs {
		r, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		triggeredAt := strVal(r, "triggered_at")
		if len(triggeredAt) >= 16 {
			triggeredAt = triggeredAt[:16]
		}
		completedAt := strVal(r, "completed_at")
		if len(completedAt) >= 16 {
			completedAt = completedAt[:16]
		}
		rows = append(rows, []string{
			truncateID(strVal(r, "id")),
			strVal(r, "source"),
			strVal(r, "status"),
			truncateID(strVal(r, "issue_id")),
			triggeredAt,
			completedAt,
		})
	}
	cli.PrintTable(os.Stdout, headers, rows)
	return nil
}

// ---------------------------------------------------------------------------
// Trigger handlers
// ---------------------------------------------------------------------------

func runAutopilotTriggerCreate(cmd *cobra.Command, args []string) error {
	kind, _ := cmd.Flags().GetString("kind")
	if kind == "" {
		return fmt.Errorf("--kind is required (schedule, webhook, or api)")
	}

	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	body := map[string]any{"kind": kind}
	if v, _ := cmd.Flags().GetString("cron"); v != "" {
		body["cron_expression"] = v
	}
	if v, _ := cmd.Flags().GetString("timezone"); v != "" {
		body["timezone"] = v
	}
	if v, _ := cmd.Flags().GetString("label"); v != "" {
		body["label"] = v
	}

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/autopilots/"+args[0]+"/triggers", body, &result); err != nil {
		return fmt.Errorf("create trigger: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Trigger created for autopilot %s.\n", truncateID(args[0]))

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		headers := []string{"ID", "KIND", "ENABLED", "CRON", "NEXT RUN"}
		rows := [][]string{{
			truncateID(strVal(result, "id")),
			strVal(result, "kind"),
			strVal(result, "enabled"),
			strVal(result, "cron_expression"),
			strVal(result, "next_run_at"),
		}}
		cli.PrintTable(os.Stdout, headers, rows)
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runAutopilotTriggerUpdate(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	body := map[string]any{}
	if cmd.Flags().Changed("enabled") {
		v, _ := cmd.Flags().GetString("enabled")
		body["enabled"] = v == "true"
	}
	if cmd.Flags().Changed("cron") {
		v, _ := cmd.Flags().GetString("cron")
		body["cron_expression"] = v
	}
	if cmd.Flags().Changed("timezone") {
		v, _ := cmd.Flags().GetString("timezone")
		body["timezone"] = v
	}
	if cmd.Flags().Changed("label") {
		v, _ := cmd.Flags().GetString("label")
		body["label"] = v
	}

	if len(body) == 0 {
		return fmt.Errorf("no fields to update; use flags like --enabled, --cron, --timezone, --label")
	}

	var result map[string]any
	if err := client.PatchJSON(ctx, "/api/autopilots/"+args[0]+"/triggers/"+args[1], body, &result); err != nil {
		return fmt.Errorf("update trigger: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Trigger %s updated.\n", truncateID(args[1]))

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		headers := []string{"ID", "KIND", "ENABLED", "CRON", "NEXT RUN"}
		rows := [][]string{{
			truncateID(strVal(result, "id")),
			strVal(result, "kind"),
			strVal(result, "enabled"),
			strVal(result, "cron_expression"),
			strVal(result, "next_run_at"),
		}}
		cli.PrintTable(os.Stdout, headers, rows)
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runAutopilotTriggerDelete(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.DeleteJSON(ctx, "/api/autopilots/"+args[0]+"/triggers/"+args[1]); err != nil {
		return fmt.Errorf("delete trigger: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Trigger %s deleted.\n", truncateID(args[1]))
	return nil
}
