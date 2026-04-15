package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

var pinCmd = &cobra.Command{
	Use:   "pin",
	Short: "Manage pinned items",
}

var pinListCmd = &cobra.Command{
	Use:   "list",
	Short: "List pinned items",
	RunE:  runPinList,
}

var pinAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Pin an item",
	RunE:  runPinAdd,
}

var pinRemoveCmd = &cobra.Command{
	Use:   "remove <item-type> <item-id>",
	Short: "Unpin an item",
	Args:  exactArgs(2),
	RunE:  runPinRemove,
}

var pinReorderCmd = &cobra.Command{
	Use:   "reorder",
	Short: "Reorder pinned items",
	RunE:  runPinReorder,
}

func init() {
	pinCmd.AddCommand(pinListCmd)
	pinCmd.AddCommand(pinAddCmd)
	pinCmd.AddCommand(pinRemoveCmd)
	pinCmd.AddCommand(pinReorderCmd)

	// pin list
	pinListCmd.Flags().String("output", "table", "Output format: table or json")

	// pin add
	pinAddCmd.Flags().String("type", "", "Item type: issue or project (required)")
	pinAddCmd.Flags().String("id", "", "Item ID (required)")
	pinAddCmd.Flags().String("output", "json", "Output format: table or json")

	// pin reorder
	pinReorderCmd.Flags().String("items", "", `JSON array of {id, position} objects (required)`)
}

func runPinList(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var pins []map[string]any
	if err := client.GetJSON(ctx, "/api/pins", &pins); err != nil {
		return fmt.Errorf("list pins: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, pins)
	}

	headers := []string{"ID", "TYPE", "ITEM ID", "TITLE", "STATUS", "POSITION"}
	rows := make([][]string, 0, len(pins))
	for _, p := range pins {
		rows = append(rows, []string{
			truncateID(strVal(p, "id")),
			strVal(p, "item_type"),
			truncateID(strVal(p, "item_id")),
			strVal(p, "title"),
			strVal(p, "status"),
			strVal(p, "position"),
		})
	}
	cli.PrintTable(os.Stdout, headers, rows)
	return nil
}

func runPinAdd(cmd *cobra.Command, _ []string) error {
	itemType, _ := cmd.Flags().GetString("type")
	if itemType == "" {
		return fmt.Errorf("--type is required (issue or project)")
	}
	itemID, _ := cmd.Flags().GetString("id")
	if itemID == "" {
		return fmt.Errorf("--id is required")
	}

	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	body := map[string]any{
		"item_type": itemType,
		"item_id":   itemID,
	}

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/pins", body, &result); err != nil {
		return fmt.Errorf("add pin: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Pinned %s %s.\n", itemType, truncateID(itemID))

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runPinRemove(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.DeleteJSON(ctx, "/api/pins/"+args[0]+"/"+args[1]); err != nil {
		return fmt.Errorf("remove pin: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Unpinned %s %s.\n", args[0], truncateID(args[1]))
	return nil
}

func runPinReorder(cmd *cobra.Command, _ []string) error {
	itemsStr, _ := cmd.Flags().GetString("items")
	if itemsStr == "" {
		return fmt.Errorf("--items is required (JSON array of {id, position} objects)")
	}

	var items []map[string]any
	if err := json.Unmarshal([]byte(itemsStr), &items); err != nil {
		return fmt.Errorf("invalid --items JSON: %w", err)
	}

	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	body := map[string]any{"items": items}
	if err := client.PutJSON(ctx, "/api/pins/reorder", body, nil); err != nil {
		return fmt.Errorf("reorder pins: %w", err)
	}

	fmt.Fprintln(os.Stderr, "Pins reordered.")
	return nil
}
