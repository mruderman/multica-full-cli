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

var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "Work with chat sessions",
}

var chatListCmd = &cobra.Command{
	Use:   "list",
	Short: "List chat sessions",
	RunE:  runChatList,
}

var chatGetCmd = &cobra.Command{
	Use:   "get <session-id>",
	Short: "Get chat session details",
	Args:  exactArgs(1),
	RunE:  runChatGet,
}

var chatCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new chat session",
	RunE:  runChatCreate,
}

var chatArchiveCmd = &cobra.Command{
	Use:   "archive <session-id>",
	Short: "Archive a chat session",
	Args:  exactArgs(1),
	RunE:  runChatArchive,
}

var chatSendCmd = &cobra.Command{
	Use:   "send <session-id>",
	Short: "Send a message in a chat session",
	Args:  exactArgs(1),
	RunE:  runChatSend,
}

var chatMessagesCmd = &cobra.Command{
	Use:   "messages <session-id>",
	Short: "List messages in a chat session",
	Args:  exactArgs(1),
	RunE:  runChatMessages,
}

var chatReadCmd = &cobra.Command{
	Use:   "read <session-id>",
	Short: "Mark a chat session as read",
	Args:  exactArgs(1),
	RunE:  runChatRead,
}

func init() {
	chatCmd.AddCommand(chatListCmd)
	chatCmd.AddCommand(chatGetCmd)
	chatCmd.AddCommand(chatCreateCmd)
	chatCmd.AddCommand(chatArchiveCmd)
	chatCmd.AddCommand(chatSendCmd)
	chatCmd.AddCommand(chatMessagesCmd)
	chatCmd.AddCommand(chatReadCmd)

	// chat list
	chatListCmd.Flags().String("status", "", "Filter by status (use 'all' to include archived)")
	chatListCmd.Flags().String("output", "table", "Output format: table or json")

	// chat get
	chatGetCmd.Flags().String("output", "json", "Output format: table or json")

	// chat create
	chatCreateCmd.Flags().String("agent-id", "", "Agent ID (required)")
	chatCreateCmd.Flags().String("title", "", "Session title (required)")
	chatCreateCmd.Flags().String("output", "json", "Output format: table or json")

	// chat send
	chatSendCmd.Flags().String("content", "", "Message content (required unless --content-stdin)")
	chatSendCmd.Flags().Bool("content-stdin", false, "Read message content from stdin")
	chatSendCmd.Flags().String("output", "json", "Output format: table or json")

	// chat messages
	chatMessagesCmd.Flags().String("output", "table", "Output format: table or json")
}

func runChatList(cmd *cobra.Command, _ []string) error {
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

	path := "/api/chat/sessions"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var sessions []map[string]any
	if err := client.GetJSON(ctx, path, &sessions); err != nil {
		return fmt.Errorf("list chat sessions: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, sessions)
	}

	headers := []string{"ID", "AGENT", "TITLE", "STATUS", "UNREAD", "CREATED"}
	rows := make([][]string, 0, len(sessions))
	for _, s := range sessions {
		created := strVal(s, "created_at")
		if len(created) >= 10 {
			created = created[:10]
		}
		rows = append(rows, []string{
			truncateID(strVal(s, "id")),
			truncateID(strVal(s, "agent_id")),
			strVal(s, "title"),
			strVal(s, "status"),
			strVal(s, "has_unread"),
			created,
		})
	}
	cli.PrintTable(os.Stdout, headers, rows)
	return nil
}

func runChatGet(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var session map[string]any
	if err := client.GetJSON(ctx, "/api/chat/sessions/"+args[0], &session); err != nil {
		return fmt.Errorf("get chat session: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		headers := []string{"ID", "AGENT", "TITLE", "STATUS", "CREATED"}
		rows := [][]string{{
			truncateID(strVal(session, "id")),
			truncateID(strVal(session, "agent_id")),
			strVal(session, "title"),
			strVal(session, "status"),
			strVal(session, "created_at"),
		}}
		cli.PrintTable(os.Stdout, headers, rows)
		return nil
	}
	return cli.PrintJSON(os.Stdout, session)
}

func runChatCreate(cmd *cobra.Command, _ []string) error {
	agentID, _ := cmd.Flags().GetString("agent-id")
	if agentID == "" {
		return fmt.Errorf("--agent-id is required")
	}
	title, _ := cmd.Flags().GetString("title")
	if title == "" {
		return fmt.Errorf("--title is required")
	}

	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	body := map[string]any{
		"agent_id": agentID,
		"title":    title,
	}

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/chat/sessions", body, &result); err != nil {
		return fmt.Errorf("create chat session: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Chat session created.\n")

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

func runChatArchive(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.DeleteJSON(ctx, "/api/chat/sessions/"+args[0]); err != nil {
		return fmt.Errorf("archive chat session: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Chat session %s archived.\n", truncateID(args[0]))
	return nil
}

func runChatSend(cmd *cobra.Command, args []string) error {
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
	if err := client.PostJSON(ctx, "/api/chat/sessions/"+args[0]+"/messages", body, &result); err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Message sent.\n")

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runChatMessages(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var messages []map[string]any
	if err := client.GetJSON(ctx, "/api/chat/sessions/"+args[0]+"/messages", &messages); err != nil {
		return fmt.Errorf("list messages: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, messages)
	}

	headers := []string{"ID", "ROLE", "CONTENT", "CREATED"}
	rows := make([][]string, 0, len(messages))
	for _, m := range messages {
		content := strVal(m, "content")
		if utf8.RuneCountInString(content) > 80 {
			runes := []rune(content)
			content = string(runes[:77]) + "..."
		}
		created := strVal(m, "created_at")
		if len(created) >= 16 {
			created = created[:16]
		}
		rows = append(rows, []string{
			truncateID(strVal(m, "id")),
			strVal(m, "role"),
			content,
			created,
		})
	}
	cli.PrintTable(os.Stdout, headers, rows)
	return nil
}

func runChatRead(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.PostJSON(ctx, "/api/chat/sessions/"+args[0]+"/read", nil, nil); err != nil {
		return fmt.Errorf("mark session read: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Chat session %s marked as read.\n", truncateID(args[0]))
	return nil
}
