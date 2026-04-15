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
	Short: "Add or remove reactions on comments",
}

var reactAddCmd = &cobra.Command{
	Use:   "add <comment-id>",
	Short: "Add a reaction to a comment",
	Args:  exactArgs(1),
	RunE:  runReactAdd,
}

var reactRemoveCmd = &cobra.Command{
	Use:   "remove <comment-id>",
	Short: "Remove a reaction from a comment",
	Args:  exactArgs(1),
	RunE:  runReactRemove,
}

func init() {
	reactCmd.AddCommand(reactAddCmd)
	reactCmd.AddCommand(reactRemoveCmd)

	// react add
	reactAddCmd.Flags().String("emoji", "", "Emoji to react with (required)")
	reactAddCmd.Flags().String("output", "json", "Output format: table or json")

	// react remove
	reactRemoveCmd.Flags().String("emoji", "", "Emoji to remove (required)")
}

func runReactAdd(cmd *cobra.Command, args []string) error {
	emoji, _ := cmd.Flags().GetString("emoji")
	if emoji == "" {
		return fmt.Errorf("--emoji is required")
	}

	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	body := map[string]any{"emoji": emoji}
	var result map[string]any
	if err := client.PostJSON(ctx, "/api/comments/"+args[0]+"/reactions", body, &result); err != nil {
		return fmt.Errorf("add reaction: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Reaction %s added to comment %s.\n", emoji, truncateID(args[0]))

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runReactRemove(cmd *cobra.Command, args []string) error {
	emoji, _ := cmd.Flags().GetString("emoji")
	if emoji == "" {
		return fmt.Errorf("--emoji is required")
	}

	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	body := map[string]any{"emoji": emoji}
	if err := client.DeleteJSONWithBody(ctx, "/api/comments/"+args[0]+"/reactions", body); err != nil {
		return fmt.Errorf("remove reaction: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Reaction %s removed from comment %s.\n", emoji, truncateID(args[0]))
	return nil
}
