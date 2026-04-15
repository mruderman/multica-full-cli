package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

var subscribeCmd = &cobra.Command{
	Use:   "subscribe",
	Short: "Manage issue subscribers",
}

var subscribeListCmd = &cobra.Command{
	Use:   "list <issue-id>",
	Short: "List subscribers for an issue",
	Args:  exactArgs(1),
	RunE:  runSubscribeList,
}

var subscribeAddCmd = &cobra.Command{
	Use:   "add <issue-id>",
	Short: "Subscribe to an issue",
	Args:  exactArgs(1),
	RunE:  runSubscribeAdd,
}

var subscribeRemoveCmd = &cobra.Command{
	Use:   "remove <issue-id>",
	Short: "Unsubscribe from an issue",
	Args:  exactArgs(1),
	RunE:  runSubscribeRemove,
}

func init() {
	subscribeCmd.AddCommand(subscribeListCmd)
	subscribeCmd.AddCommand(subscribeAddCmd)
	subscribeCmd.AddCommand(subscribeRemoveCmd)

	subscribeListCmd.Flags().String("output", "table", "Output format: table or json")

	subscribeAddCmd.Flags().String("user-id", "", "Override subscriber user or agent ID")
	subscribeAddCmd.Flags().String("user-type", "", "Override subscriber type: member or agent")
	subscribeAddCmd.Flags().String("output", "json", "Output format: table or json")

	subscribeRemoveCmd.Flags().String("user-id", "", "Override subscriber user or agent ID")
	subscribeRemoveCmd.Flags().String("user-type", "", "Override subscriber type: member or agent")
	subscribeRemoveCmd.Flags().String("output", "json", "Output format: table or json")
}

func runSubscribeList(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var subscribers []map[string]any
	if err := client.GetJSON(ctx, "/api/issues/"+args[0]+"/subscribers", &subscribers); err != nil {
		return fmt.Errorf("list subscribers: %w", err)
	}

	if outputFormat(cmd) == "json" {
		return cli.PrintJSON(os.Stdout, subscribers)
	}

	rows := make([][]string, 0, len(subscribers))
	for _, subscriber := range subscribers {
		rows = append(rows, []string{
			strVal(subscriber, "user_type"),
			strVal(subscriber, "user_id"),
			strVal(subscriber, "reason"),
			compactTimestamp(strVal(subscriber, "created_at")),
		})
	}
	cli.PrintTable(os.Stdout, []string{"TYPE", "USER ID", "REASON", "CREATED"}, rows)
	return nil
}

func runSubscribeAdd(cmd *cobra.Command, args []string) error {
	return runSubscribeMutation(cmd, args[0], "/subscribe", "subscribed")
}

func runSubscribeRemove(cmd *cobra.Command, args []string) error {
	return runSubscribeMutation(cmd, args[0], "/unsubscribe", "unsubscribed")
}

func runSubscribeMutation(cmd *cobra.Command, issueID, actionPath, verb string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	body := map[string]any{}
	if userID, _ := cmd.Flags().GetString("user-id"); userID != "" {
		body["user_id"] = userID
	}
	if userType, _ := cmd.Flags().GetString("user-type"); userType != "" {
		body["user_type"] = userType
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/issues/"+issueID+actionPath, body, &result); err != nil {
		return fmt.Errorf("%s issue: %w", verb, err)
	}

	fmt.Fprintf(os.Stderr, "Issue %s %s.\n", truncateID(issueID), verb)
	if outputFormat(cmd) == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}
