package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

var inboxCmd = &cobra.Command{
	Use:   "inbox",
	Short: "Manage inbox notifications",
}

var inboxListCmd = &cobra.Command{
	Use:   "list",
	Short: "List inbox items",
	RunE:  runInboxList,
}

var inboxCountCmd = &cobra.Command{
	Use:   "count",
	Short: "Get unread inbox count",
	RunE:  runInboxCount,
}

var inboxReadCmd = &cobra.Command{
	Use:   "read <id>",
	Short: "Mark an inbox item as read",
	Args:  exactArgs(1),
	RunE:  runInboxRead,
}

var inboxArchiveCmd = &cobra.Command{
	Use:   "archive <id>",
	Short: "Archive an inbox item",
	Args:  exactArgs(1),
	RunE:  runInboxArchive,
}

var inboxMarkAllReadCmd = &cobra.Command{
	Use:   "mark-all-read",
	Short: "Mark all inbox items as read",
	RunE:  runInboxMarkAllRead,
}

var inboxArchiveAllCmd = &cobra.Command{
	Use:   "archive-all",
	Short: "Archive all inbox items",
	RunE:  runInboxArchiveAll,
}

var inboxArchiveReadCmd = &cobra.Command{
	Use:   "archive-read",
	Short: "Archive all read inbox items",
	RunE:  runInboxArchiveRead,
}

var inboxArchiveCompletedCmd = &cobra.Command{
	Use:   "archive-completed",
	Short: "Archive inbox items for completed issues",
	RunE:  runInboxArchiveCompleted,
}

func init() {
	inboxCmd.AddCommand(inboxListCmd)
	inboxCmd.AddCommand(inboxCountCmd)
	inboxCmd.AddCommand(inboxReadCmd)
	inboxCmd.AddCommand(inboxArchiveCmd)
	inboxCmd.AddCommand(inboxMarkAllReadCmd)
	inboxCmd.AddCommand(inboxArchiveAllCmd)
	inboxCmd.AddCommand(inboxArchiveReadCmd)
	inboxCmd.AddCommand(inboxArchiveCompletedCmd)

	// inbox list
	inboxListCmd.Flags().String("output", "table", "Output format: table or json")

	// inbox count
	inboxCountCmd.Flags().String("output", "json", "Output format: table or json")

	// inbox read
	inboxReadCmd.Flags().String("output", "json", "Output format: table or json")

	// inbox archive
	inboxArchiveCmd.Flags().String("output", "json", "Output format: table or json")
}

func runInboxList(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var items []map[string]any
	if err := client.GetJSON(ctx, "/api/inbox", &items); err != nil {
		return fmt.Errorf("list inbox: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, items)
	}

	headers := []string{"ID", "TYPE", "TITLE", "SEVERITY", "READ", "ARCHIVED", "CREATED"}
	rows := make([][]string, 0, len(items))
	for _, item := range items {
		created := strVal(item, "created_at")
		if len(created) >= 16 {
			created = created[:16]
		}
		rows = append(rows, []string{
			truncateID(strVal(item, "id")),
			strVal(item, "type"),
			strVal(item, "title"),
			strVal(item, "severity"),
			strVal(item, "read"),
			strVal(item, "archived"),
			created,
		})
	}
	cli.PrintTable(os.Stdout, headers, rows)
	return nil
}

func runInboxCount(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.GetJSON(ctx, "/api/inbox/unread-count", &result); err != nil {
		return fmt.Errorf("get unread count: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		fmt.Fprintf(os.Stdout, "Unread: %v\n", result["count"])
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runInboxRead(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/inbox/"+args[0]+"/read", nil, &result); err != nil {
		return fmt.Errorf("mark read: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Inbox item %s marked as read.\n", truncateID(args[0]))

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runInboxArchive(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/inbox/"+args[0]+"/archive", nil, &result); err != nil {
		return fmt.Errorf("archive item: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Inbox item %s archived.\n", truncateID(args[0]))

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runInboxMarkAllRead(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/inbox/mark-all-read", nil, &result); err != nil {
		return fmt.Errorf("mark all read: %w", err)
	}

	fmt.Fprintf(os.Stderr, "All inbox items marked as read (%v items).\n", result["count"])
	return nil
}

func runInboxArchiveAll(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/inbox/archive-all", nil, &result); err != nil {
		return fmt.Errorf("archive all: %w", err)
	}

	fmt.Fprintf(os.Stderr, "All inbox items archived (%v items).\n", result["count"])
	return nil
}

func runInboxArchiveRead(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/inbox/archive-all-read", nil, &result); err != nil {
		return fmt.Errorf("archive read items: %w", err)
	}

	fmt.Fprintf(os.Stderr, "All read inbox items archived (%v items).\n", result["count"])
	return nil
}

func runInboxArchiveCompleted(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/inbox/archive-completed", nil, &result); err != nil {
		return fmt.Errorf("archive completed: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Completed issue inbox items archived (%v items).\n", result["count"])
	return nil
}
