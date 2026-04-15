package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

var commentCmd = &cobra.Command{
	Use:   "comment",
	Short: "Work with issue comments",
}

var commentListCmd = &cobra.Command{
	Use:   "list <issue-id>",
	Short: "List comments on an issue",
	Args:  exactArgs(1),
	RunE:  runIssueCommentList,
}

var commentAddCmd = &cobra.Command{
	Use:   "add <issue-id>",
	Short: "Add a comment to an issue",
	Args:  exactArgs(1),
	RunE:  runCommentAdd,
}

var commentEditCmd = &cobra.Command{
	Use:   "edit <comment-id>",
	Short: "Edit an existing comment",
	Args:  exactArgs(1),
	RunE:  runCommentEdit,
}

var commentDeleteCmd = &cobra.Command{
	Use:   "delete <comment-id>",
	Short: "Delete a comment",
	Args:  exactArgs(1),
	RunE:  runIssueCommentDelete,
}

func init() {
	commentCmd.AddCommand(commentListCmd)
	commentCmd.AddCommand(commentAddCmd)
	commentCmd.AddCommand(commentEditCmd)
	commentCmd.AddCommand(commentDeleteCmd)

	commentListCmd.Flags().String("output", "table", "Output format: table or json")
	commentListCmd.Flags().Int("limit", 0, "Maximum number of comments to return (0 = all)")
	commentListCmd.Flags().Int("offset", 0, "Number of comments to skip")
	commentListCmd.Flags().String("since", "", "Only return comments created after this timestamp (RFC3339)")

	commentAddCmd.Flags().String("content", "", "Comment content (required unless --content-stdin)")
	commentAddCmd.Flags().Bool("content-stdin", false, "Read comment content from stdin")
	commentAddCmd.Flags().String("parent", "", "Parent comment ID")
	commentAddCmd.Flags().StringSlice("attachment", nil, "File path(s) to attach")
	commentAddCmd.Flags().String("output", "json", "Output format: table or json")

	commentEditCmd.Flags().String("content", "", "Updated comment content (required unless --content-stdin)")
	commentEditCmd.Flags().Bool("content-stdin", false, "Read updated comment content from stdin")
	commentEditCmd.Flags().String("output", "json", "Output format: table or json")
}

func runCommentAdd(cmd *cobra.Command, args []string) error {
	content, err := readContent(cmd, "content", "content-stdin")
	if err != nil {
		return err
	}

	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	issueID := args[0]
	attachments, _ := cmd.Flags().GetStringSlice("attachment")
	timeout := 15 * time.Second
	if len(attachments) > 0 {
		timeout = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	attachmentIDs, err := uploadAttachmentIDs(ctx, client, issueID, attachments)
	if err != nil {
		return err
	}

	body := map[string]any{"content": content}
	if parentID, _ := cmd.Flags().GetString("parent"); parentID != "" {
		body["parent_id"] = parentID
	}
	if len(attachmentIDs) > 0 {
		body["attachment_ids"] = attachmentIDs
	}

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/issues/"+issueID+"/comments", body, &result); err != nil {
		return fmt.Errorf("add comment: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Comment added to issue %s.\n", truncateID(issueID))
	if outputFormat(cmd) == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runCommentEdit(cmd *cobra.Command, args []string) error {
	content, err := readContent(cmd, "content", "content-stdin")
	if err != nil {
		return err
	}

	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.PutJSON(ctx, "/api/comments/"+args[0], map[string]any{"content": content}, &result); err != nil {
		return fmt.Errorf("edit comment: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Comment %s updated.\n", truncateID(args[0]))
	if outputFormat(cmd) == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}
