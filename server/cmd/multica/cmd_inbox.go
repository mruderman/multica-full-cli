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
	Short: "List inbox notifications",
	RunE:  runInboxList,
}

var inboxUnreadCountCmd = &cobra.Command{
	Use:   "unread-count",
	Short: "Show unread inbox count",
	RunE:  runInboxUnreadCount,
}

var inboxReadCmd = &cobra.Command{
	Use:   "read <item-id>",
	Short: "Mark an inbox item as read",
	Args:  exactArgs(1),
	RunE:  runInboxRead,
}

var inboxArchiveCmd = &cobra.Command{
	Use:   "archive <item-id>",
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

var inboxArchiveAllReadCmd = &cobra.Command{
	Use:   "archive-all-read",
	Short: "Archive all read inbox items",
	RunE:  runInboxArchiveAllRead,
}

var inboxArchiveCompletedCmd = &cobra.Command{
	Use:   "archive-completed",
	Short: "Archive completed issue notifications",
	RunE:  runInboxArchiveCompleted,
}

func init() {
	inboxCmd.AddCommand(inboxListCmd)
	inboxCmd.AddCommand(inboxUnreadCountCmd)
	inboxCmd.AddCommand(inboxReadCmd)
	inboxCmd.AddCommand(inboxArchiveCmd)
	inboxCmd.AddCommand(inboxMarkAllReadCmd)
	inboxCmd.AddCommand(inboxArchiveAllCmd)
	inboxCmd.AddCommand(inboxArchiveAllReadCmd)
	inboxCmd.AddCommand(inboxArchiveCompletedCmd)

	inboxListCmd.Flags().String("output", "table", "Output format: table or json")
	inboxUnreadCountCmd.Flags().String("output", "json", "Output format: table or json")
	inboxReadCmd.Flags().String("output", "json", "Output format: table or json")
	inboxArchiveCmd.Flags().String("output", "json", "Output format: table or json")
	inboxMarkAllReadCmd.Flags().String("output", "json", "Output format: table or json")
	inboxArchiveAllCmd.Flags().String("output", "json", "Output format: table or json")
	inboxArchiveAllReadCmd.Flags().String("output", "json", "Output format: table or json")
	inboxArchiveCompletedCmd.Flags().String("output", "json", "Output format: table or json")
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
	if outputFormat(cmd) == "json" {
		return cli.PrintJSON(os.Stdout, items)
	}

	rows := make([][]string, 0, len(items))
	for _, item := range items {
		rows = append(rows, []string{
			strVal(item, "id"),
			strVal(item, "severity"),
			strVal(item, "type"),
			truncateText(strVal(item, "title"), 36),
			fmt.Sprintf("%t", boolVal(item, "read")),
			fmt.Sprintf("%t", boolVal(item, "archived")),
			compactTimestamp(strVal(item, "created_at")),
		})
	}
	cli.PrintTable(os.Stdout, []string{"ID", "SEVERITY", "TYPE", "TITLE", "READ", "ARCHIVED", "CREATED"}, rows)
	return nil
}

func runInboxUnreadCount(cmd *cobra.Command, _ []string) error {
	return runInboxSimpleGet(cmd, "/api/inbox/unread-count", "unread inbox count")
}

func runInboxRead(cmd *cobra.Command, args []string) error {
	return runInboxPostAction(cmd, "/api/inbox/"+args[0]+"/read", "Inbox item marked read.")
}

func runInboxArchive(cmd *cobra.Command, args []string) error {
	return runInboxPostAction(cmd, "/api/inbox/"+args[0]+"/archive", "Inbox item archived.")
}

func runInboxMarkAllRead(cmd *cobra.Command, _ []string) error {
	return runInboxPostAction(cmd, "/api/inbox/mark-all-read", "All inbox items marked read.")
}

func runInboxArchiveAll(cmd *cobra.Command, _ []string) error {
	return runInboxPostAction(cmd, "/api/inbox/archive-all", "All inbox items archived.")
}

func runInboxArchiveAllRead(cmd *cobra.Command, _ []string) error {
	return runInboxPostAction(cmd, "/api/inbox/archive-all-read", "All read inbox items archived.")
}

func runInboxArchiveCompleted(cmd *cobra.Command, _ []string) error {
	return runInboxPostAction(cmd, "/api/inbox/archive-completed", "Completed inbox items archived.")
}

func runInboxSimpleGet(cmd *cobra.Command, path, label string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.GetJSON(ctx, path, &result); err != nil {
		return fmt.Errorf("%s: %w", label, err)
	}
	if outputFormat(cmd) == "table" {
		cli.PrintTable(os.Stdout, []string{"COUNT"}, [][]string{{strVal(result, "count")}})
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runInboxPostAction(cmd *cobra.Command, path, message string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.PostJSON(ctx, path, map[string]any{}, &result); err != nil {
		return fmt.Errorf("inbox action: %w", err)
	}
	fmt.Fprintln(os.Stderr, message)
	if outputFormat(cmd) == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}
