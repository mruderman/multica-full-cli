package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

var activityCmd = &cobra.Command{
	Use:   "activity",
	Short: "Fetch activity streams and metrics",
}

var activityIssueCmd = &cobra.Command{
	Use:   "issue <issue-id>",
	Short: "Fetch an issue timeline",
	Args:  exactArgs(1),
	RunE:  runActivityIssue,
}

var activityRuntimeCmd = &cobra.Command{
	Use:   "runtime <runtime-id>",
	Short: "Fetch runtime task activity",
	Args:  exactArgs(1),
	RunE:  runActivityRuntime,
}

var activityAssigneeFrequencyCmd = &cobra.Command{
	Use:   "assignee-frequency",
	Short: "Fetch assignee frequency metrics for the current user",
	RunE:  runActivityAssigneeFrequency,
}

func init() {
	activityCmd.AddCommand(activityIssueCmd)
	activityCmd.AddCommand(activityRuntimeCmd)
	activityCmd.AddCommand(activityAssigneeFrequencyCmd)

	activityIssueCmd.Flags().String("output", "table", "Output format: table or json")
	activityRuntimeCmd.Flags().String("output", "table", "Output format: table or json")
	activityAssigneeFrequencyCmd.Flags().String("output", "table", "Output format: table or json")
}

func runActivityIssue(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var entries []map[string]any
	if err := client.GetJSON(ctx, "/api/issues/"+args[0]+"/timeline", &entries); err != nil {
		return fmt.Errorf("fetch issue activity: %w", err)
	}

	if outputFormat(cmd) == "json" {
		return cli.PrintJSON(os.Stdout, entries)
	}

	rows := make([][]string, 0, len(entries))
	for _, entry := range entries {
		detail := strVal(entry, "action")
		if strVal(entry, "type") == "comment" {
			detail = truncateText(strVal(entry, "content"), 60)
		}
		rows = append(rows, []string{
			strVal(entry, "type"),
			strVal(entry, "actor_type") + ":" + truncateID(strVal(entry, "actor_id")),
			detail,
			compactTimestamp(strVal(entry, "created_at")),
		})
	}
	cli.PrintTable(os.Stdout, []string{"TYPE", "ACTOR", "DETAIL", "CREATED"}, rows)
	return nil
}

func runActivityRuntime(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var entries []map[string]any
	if err := client.GetJSON(ctx, "/api/runtimes/"+args[0]+"/activity", &entries); err != nil {
		return fmt.Errorf("fetch runtime activity: %w", err)
	}

	if outputFormat(cmd) == "json" {
		return cli.PrintJSON(os.Stdout, entries)
	}

	rows := make([][]string, 0, len(entries))
	for _, entry := range entries {
		rows = append(rows, []string{
			strVal(entry, "hour"),
			strVal(entry, "count"),
		})
	}
	cli.PrintTable(os.Stdout, []string{"HOUR", "COUNT"}, rows)
	return nil
}

func runActivityAssigneeFrequency(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var entries []map[string]any
	if err := client.GetJSON(ctx, "/api/assignee-frequency", &entries); err != nil {
		return fmt.Errorf("fetch assignee frequency: %w", err)
	}

	if outputFormat(cmd) == "json" {
		return cli.PrintJSON(os.Stdout, entries)
	}

	rows := make([][]string, 0, len(entries))
	for _, entry := range entries {
		rows = append(rows, []string{
			strVal(entry, "assignee_type"),
			strVal(entry, "assignee_id"),
			strVal(entry, "frequency"),
		})
	}
	cli.PrintTable(os.Stdout, []string{"TYPE", "ASSIGNEE ID", "FREQUENCY"}, rows)
	return nil
}
