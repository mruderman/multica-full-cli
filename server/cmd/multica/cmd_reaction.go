package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

var reactCmd = &cobra.Command{
	Use:   "react",
	Short: "Add or remove emoji reactions",
}

var reactAddCmd = &cobra.Command{
	Use:   "add <issue|comment> <id>",
	Short: "Add a reaction to an issue or comment",
	Args:  exactArgs(2),
	RunE:  runReactionAdd,
}

var reactRemoveCmd = &cobra.Command{
	Use:   "remove <issue|comment> <id>",
	Short: "Remove a reaction from an issue or comment",
	Args:  exactArgs(2),
	RunE:  runReactionRemove,
}

func init() {
	reactCmd.AddCommand(reactAddCmd)
	reactCmd.AddCommand(reactRemoveCmd)

	reactAddCmd.Flags().String("emoji", "", "Emoji to add")
	reactAddCmd.Flags().String("output", "json", "Output format: table or json")
	reactAddCmd.MarkFlagRequired("emoji")

	reactRemoveCmd.Flags().String("emoji", "", "Emoji to remove")
	reactRemoveCmd.MarkFlagRequired("emoji")
}

func runReactionAdd(cmd *cobra.Command, args []string) error {
	return runReactionMutation(cmd, args[0], args[1], false)
}

func runReactionRemove(cmd *cobra.Command, args []string) error {
	return runReactionMutation(cmd, args[0], args[1], true)
}

func runReactionMutation(cmd *cobra.Command, targetType, targetID string, remove bool) error {
	path, label, err := reactionPath(targetType, targetID)
	if err != nil {
		return err
	}

	emoji, _ := cmd.Flags().GetString("emoji")
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if remove {
		if err := client.DeleteJSONWithBody(ctx, path, map[string]any{"emoji": emoji}); err != nil {
			return fmt.Errorf("remove reaction: %w", err)
		}
		fmt.Fprintf(os.Stderr, "Reaction removed from %s %s.\n", label, truncateID(targetID))
		return nil
	}

	var result map[string]any
	if err := client.PostJSON(ctx, path, map[string]any{"emoji": emoji}, &result); err != nil {
		return fmt.Errorf("add reaction: %w", err)
	}
	fmt.Fprintf(os.Stderr, "Reaction added to %s %s.\n", label, truncateID(targetID))
	if outputFormat(cmd) == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func reactionPath(targetType, targetID string) (string, string, error) {
	switch targetType {
	case "issue":
		return "/api/issues/" + targetID + "/reactions", "issue", nil
	case "comment":
		return "/api/comments/" + targetID + "/reactions", "comment", nil
	default:
		return "", "", fmt.Errorf("target must be issue or comment")
	}
}
