package main

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

var commentCmd = &cobra.Command{
	Use:   "comment",
	Short: "Work with comments",
}

var commentListCmd = &cobra.Command{
	Use:   "list <issue-id>",
	Short: "List comments on an issue",
	Args:  exactArgs(1),
	RunE:  runCommentList,
}

var commentAddCmd = &cobra.Command{
	Use:   "add <issue-id>",
	Short: "Add a comment to an issue",
	Args:  exactArgs(1),
	RunE:  runCommentAdd,
}

var commentUpdateCmd = &cobra.Command{
	Use:   "update <comment-id>",
	Short: "Update a comment",
	Args:  exactArgs(1),
	RunE:  runCommentUpdate,
}

var commentDeleteCmd = &cobra.Command{
	Use:   "delete <comment-id>",
	Short: "Delete a comment",
	Args:  exactArgs(1),
	RunE:  runCommentDelete,
}

func init() {
	commentCmd.AddCommand(commentListCmd)
	commentCmd.AddCommand(commentAddCmd)
	commentCmd.AddCommand(commentUpdateCmd)
	commentCmd.AddCommand(commentDeleteCmd)

	// comment list
	commentListCmd.Flags().String("output", "table", "Output format: table or json")
	commentListCmd.Flags().Int("limit", 0, "Maximum number of comments to return (0 = all)")
	commentListCmd.Flags().Int("offset", 0, "Number of comments to skip")

	// comment add
	commentAddCmd.Flags().String("content", "", "Comment content (required unless --content-stdin)")
	commentAddCmd.Flags().Bool("content-stdin", false, "Read comment content from stdin")
	commentAddCmd.Flags().String("parent", "", "Parent comment ID (reply to a specific comment)")
	commentAddCmd.Flags().String("output", "json", "Output format: table or json")

	// comment update
	commentUpdateCmd.Flags().String("content", "", "New comment content (required unless --content-stdin)")
	commentUpdateCmd.Flags().Bool("content-stdin", false, "Read comment content from stdin")
	commentUpdateCmd.Flags().String("output", "json", "Output format: table or json")

	// comment delete (no extra flags)
}

func runCommentList(cmd *cobra.Command, args []string) error {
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

	path := "/api/issues/" + args[0] + "/comments"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var comments []map[string]any
	usePagination := params.Has("limit") || params.Has("offset")
	if usePagination {
		respHeaders, getErr := client.GetJSONWithHeaders(ctx, path, &comments)
		if getErr != nil {
			return fmt.Errorf("list comments: %w", getErr)
		}
		if total := respHeaders.Get("X-Total-Count"); total != "" {
			fmt.Fprintf(os.Stderr, "Showing %d of %s comments.\n", len(comments), total)
		}
	} else {
		if err := client.GetJSON(ctx, path, &comments); err != nil {
			return fmt.Errorf("list comments: %w", err)
		}
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, comments)
	}

	headers := []string{"ID", "AUTHOR", "CONTENT", "TYPE", "CREATED"}
	rows := make([][]string, 0, len(comments))
	for _, c := range comments {
		content := strVal(c, "content")
		if utf8.RuneCountInString(content) > 80 {
			runes := []rune(content)
			content = string(runes[:77]) + "..."
		}
		created := strVal(c, "created_at")
		if len(created) >= 16 {
			created = created[:16]
		}
		rows = append(rows, []string{
			truncateID(strVal(c, "id")),
			strVal(c, "author_type") + ":" + truncateID(strVal(c, "author_id")),
			content,
			strVal(c, "type"),
			created,
		})
	}
	cli.PrintTable(os.Stdout, headers, rows)
	return nil
}

func runCommentAdd(cmd *cobra.Command, args []string) error {
	content, _ := cmd.Flags().GetString("content")
	useStdin, _ := cmd.Flags().GetBool("content-stdin")

	if content != "" && useStdin {
		return fmt.Errorf("--content and --content-stdin are mutually exclusive")
	}
	if useStdin {
		data, readErr := io.ReadAll(os.Stdin)
		if readErr != nil {
			return fmt.Errorf("read stdin: %w", readErr)
		}
		content = strings.TrimSuffix(string(data), "\n")
		if content == "" {
			return fmt.Errorf("stdin content is empty")
		}
	}
	if content == "" {
		return fmt.Errorf("--content or --content-stdin is required")
	}

	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	body := map[string]any{"content": content}
	if parentID, _ := cmd.Flags().GetString("parent"); parentID != "" {
		body["parent_id"] = parentID
	}

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/issues/"+args[0]+"/comments", body, &result); err != nil {
		return fmt.Errorf("add comment: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Comment added to issue %s.\n", truncateID(args[0]))

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runCommentUpdate(cmd *cobra.Command, args []string) error {
	content, _ := cmd.Flags().GetString("content")
	useStdin, _ := cmd.Flags().GetBool("content-stdin")

	if content != "" && useStdin {
		return fmt.Errorf("--content and --content-stdin are mutually exclusive")
	}
	if useStdin {
		data, readErr := io.ReadAll(os.Stdin)
		if readErr != nil {
			return fmt.Errorf("read stdin: %w", readErr)
		}
		content = strings.TrimSuffix(string(data), "\n")
		if content == "" {
			return fmt.Errorf("stdin content is empty")
		}
	}
	if content == "" {
		return fmt.Errorf("--content or --content-stdin is required")
	}

	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	body := map[string]any{"content": content}
	var result map[string]any
	if err := client.PutJSON(ctx, "/api/comments/"+args[0], body, &result); err != nil {
		return fmt.Errorf("update comment: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Comment %s updated.\n", truncateID(args[0]))

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runCommentDelete(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.DeleteJSON(ctx, "/api/comments/"+args[0]); err != nil {
		return fmt.Errorf("delete comment: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Comment %s deleted.\n", truncateID(args[0]))
	return nil
}
