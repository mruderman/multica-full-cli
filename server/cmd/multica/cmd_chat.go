package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "Manage direct chat sessions",
}

var chatListCmd = &cobra.Command{
	Use:   "list",
	Short: "List chat sessions",
	RunE:  runChatList,
}

var chatCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a chat session",
	RunE:  runChatCreate,
}

var chatGetCmd = &cobra.Command{
	Use:   "get <session-id>",
	Short: "Get a chat session",
	Args:  exactArgs(1),
	RunE:  runChatGet,
}

var chatMessagesCmd = &cobra.Command{
	Use:   "messages <session-id>",
	Short: "List chat messages",
	Args:  exactArgs(1),
	RunE:  runChatMessages,
}

var chatSendCmd = &cobra.Command{
	Use:   "send <session-id>",
	Short: "Send a chat message",
	Args:  exactArgs(1),
	RunE:  runChatSend,
}

var chatReadCmd = &cobra.Command{
	Use:   "read <session-id>",
	Short: "Mark a chat session as read",
	Args:  exactArgs(1),
	RunE:  runChatRead,
}

var chatArchiveCmd = &cobra.Command{
	Use:   "archive <session-id>",
	Short: "Archive a chat session",
	Args:  exactArgs(1),
	RunE:  runChatArchive,
}

var chatPendingTasksCmd = &cobra.Command{
	Use:   "pending-tasks",
	Short: "List pending chat tasks",
	RunE:  runChatPendingTasks,
}

var chatPendingTaskCmd = &cobra.Command{
	Use:   "pending-task <session-id>",
	Short: "Get the pending task for a chat session",
	Args:  exactArgs(1),
	RunE:  runChatPendingTask,
}

func init() {
	chatCmd.AddCommand(chatListCmd)
	chatCmd.AddCommand(chatCreateCmd)
	chatCmd.AddCommand(chatGetCmd)
	chatCmd.AddCommand(chatMessagesCmd)
	chatCmd.AddCommand(chatSendCmd)
	chatCmd.AddCommand(chatReadCmd)
	chatCmd.AddCommand(chatArchiveCmd)
	chatCmd.AddCommand(chatPendingTasksCmd)
	chatCmd.AddCommand(chatPendingTaskCmd)

	chatListCmd.Flags().String("status", "", "Optional status filter (use 'all' for archived + active)")
	chatListCmd.Flags().String("output", "table", "Output format: table or json")

	chatCreateCmd.Flags().String("agent-id", "", "Agent ID for the chat session")
	chatCreateCmd.Flags().String("title", "", "Optional chat title")
	chatCreateCmd.Flags().String("output", "json", "Output format: table or json")
	chatCreateCmd.MarkFlagRequired("agent-id")

	chatGetCmd.Flags().String("output", "json", "Output format: table or json")
	chatMessagesCmd.Flags().String("output", "table", "Output format: table or json")

	chatSendCmd.Flags().String("content", "", "Message content")
	chatSendCmd.Flags().Bool("content-stdin", false, "Read message content from stdin")
	chatSendCmd.Flags().String("output", "json", "Output format: table or json")

	chatPendingTasksCmd.Flags().String("output", "table", "Output format: table or json")
	chatPendingTaskCmd.Flags().String("output", "json", "Output format: table or json")
}

func runChatList(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	path := "/api/chat/sessions"
	if status, _ := cmd.Flags().GetString("status"); status != "" {
		path += "?status=" + status
	}

	var sessions []map[string]any
	if err := client.GetJSON(ctx, path, &sessions); err != nil {
		return fmt.Errorf("list chat sessions: %w", err)
	}
	if outputFormat(cmd) == "json" {
		return cli.PrintJSON(os.Stdout, sessions)
	}

	rows := make([][]string, 0, len(sessions))
	for _, session := range sessions {
		rows = append(rows, []string{
			strVal(session, "id"),
			strVal(session, "agent_id"),
			truncateText(strVal(session, "title"), 32),
			strVal(session, "status"),
			fmt.Sprintf("%t", boolVal(session, "has_unread")),
			compactTimestamp(strVal(session, "updated_at")),
		})
	}
	cli.PrintTable(os.Stdout, []string{"ID", "AGENT ID", "TITLE", "STATUS", "UNREAD", "UPDATED"}, rows)
	return nil
}

func runChatCreate(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	agentID, _ := cmd.Flags().GetString("agent-id")
	title, _ := cmd.Flags().GetString("title")
	var result map[string]any
	if err := client.PostJSON(ctx, "/api/chat/sessions", map[string]any{"agent_id": agentID, "title": title}, &result); err != nil {
		return fmt.Errorf("create chat session: %w", err)
	}
	fmt.Fprintln(os.Stderr, "Chat session created.")
	if outputFormat(cmd) == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runChatGet(cmd *cobra.Command, args []string) error {
	return runChatGetJSON(cmd, "/api/chat/sessions/"+args[0], "get chat session")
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
		return fmt.Errorf("list chat messages: %w", err)
	}
	if outputFormat(cmd) == "json" {
		return cli.PrintJSON(os.Stdout, messages)
	}

	rows := make([][]string, 0, len(messages))
	for _, message := range messages {
		rows = append(rows, []string{
			strVal(message, "id"),
			strVal(message, "role"),
			truncateText(strVal(message, "content"), 60),
			strVal(message, "task_id"),
			compactTimestamp(strVal(message, "created_at")),
		})
	}
	cli.PrintTable(os.Stdout, []string{"ID", "ROLE", "CONTENT", "TASK ID", "CREATED"}, rows)
	return nil
}

func runChatSend(cmd *cobra.Command, args []string) error {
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
	if err := client.PostJSON(ctx, "/api/chat/sessions/"+args[0]+"/messages", map[string]any{"content": content}, &result); err != nil {
		return fmt.Errorf("send chat message: %w", err)
	}
	fmt.Fprintln(os.Stderr, "Chat message sent.")
	if outputFormat(cmd) == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runChatRead(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.PostJSON(ctx, "/api/chat/sessions/"+args[0]+"/read", map[string]any{}, nil); err != nil {
		return fmt.Errorf("mark chat read: %w", err)
	}
	fmt.Fprintln(os.Stderr, "Chat session marked read.")
	return nil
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
	fmt.Fprintln(os.Stderr, "Chat session archived.")
	return nil
}

func runChatPendingTasks(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.GetJSON(ctx, "/api/chat/pending-tasks", &result); err != nil {
		return fmt.Errorf("list pending chat tasks: %w", err)
	}
	if outputFormat(cmd) == "json" {
		return cli.PrintJSON(os.Stdout, result)
	}

	rows := make([][]string, 0)
	for _, item := range mapSliceVal(result, "tasks") {
		rows = append(rows, []string{
			strVal(item, "task_id"),
			strVal(item, "status"),
			strVal(item, "chat_session_id"),
		})
	}
	cli.PrintTable(os.Stdout, []string{"TASK ID", "STATUS", "SESSION ID"}, rows)
	return nil
}

func runChatPendingTask(cmd *cobra.Command, args []string) error {
	return runChatGetJSON(cmd, "/api/chat/sessions/"+args[0]+"/pending-task", "get pending chat task")
}

func runChatGetJSON(cmd *cobra.Command, path, action string) error {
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
		cli.PrintTable(os.Stdout, []string{"FIELD", "VALUE"}, [][]string{
			{"id", strVal(result, "id")},
			{"status", strVal(result, "status")},
			{"task_id", strVal(result, "task_id")},
		})
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}
