package main

import (
	"context"
	"fmt"
	"os"
	"time"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

var activityCmd = &cobra.Command{
	Use:   "activity",
	Short: "View activity and analytics",
}

var activityTimelineCmd = &cobra.Command{
	Use:   "timeline <issue-id>",
	Short: "Show the activity timeline for an issue",
	Args:  exactArgs(1),
	RunE:  runActivityTimeline,
}

var activityFrequencyCmd = &cobra.Command{
	Use:   "frequency",
	Short: "Show assignee usage frequency",
	RunE:  runActivityFrequency,
}

func init() {
	activityCmd.AddCommand(activityTimelineCmd)
	activityCmd.AddCommand(activityFrequencyCmd)

	// activity timeline
	activityTimelineCmd.Flags().String("output", "table", "Output format: table or json")

	// activity frequency
	activityFrequencyCmd.Flags().String("output", "table", "Output format: table or json")
}

func runActivityTimeline(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var entries []map[string]any
	if err := client.GetJSON(ctx, "/api/issues/"+args[0]+"/timeline", &entries); err != nil {
		return fmt.Errorf("get timeline: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, entries)
	}

	headers := []string{"TYPE", "ACTOR", "ACTION/CONTENT", "CREATED"}
	rows := make([][]string, 0, len(entries))
	for _, e := range entries {
		entryType := strVal(e, "type")

		actor := strVal(e, "actor_type") + ":" + truncateID(strVal(e, "actor_id"))

		var detail string
		if entryType == "comment" {
			detail = strVal(e, "content")
		} else {
			detail = strVal(e, "action")
		}
		if utf8.RuneCountInString(detail) > 60 {
			runes := []rune(detail)
			detail = string(runes[:57]) + "..."
		}

		created := strVal(e, "created_at")
		if len(created) >= 16 {
			created = created[:16]
		}

		rows = append(rows, []string{entryType, actor, detail, created})
	}
	cli.PrintTable(os.Stdout, headers, rows)
	return nil
}

func runActivityFrequency(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var entries []map[string]any
	if err := client.GetJSON(ctx, "/api/assignee-frequency", &entries); err != nil {
		return fmt.Errorf("get assignee frequency: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, entries)
	}

	headers := []string{"ASSIGNEE TYPE", "ASSIGNEE ID", "FREQUENCY"}
	rows := make([][]string, 0, len(entries))
	for _, e := range entries {
		rows = append(rows, []string{
			strVal(e, "assignee_type"),
			truncateID(strVal(e, "assignee_id")),
			strVal(e, "frequency"),
		})
	}
	cli.PrintTable(os.Stdout, headers, rows)
	return nil
}
