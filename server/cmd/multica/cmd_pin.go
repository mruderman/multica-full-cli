package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

var pinCmd = &cobra.Command{
	Use:   "pin",
	Short: "Pin or unpin items",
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

	pinListCmd.Flags().String("output", "table", "Output format: table or json")

	pinAddCmd.Flags().String("item-type", "", "Item type: issue or project")
	pinAddCmd.Flags().String("item-id", "", "Item ID to pin")
	pinAddCmd.Flags().String("output", "json", "Output format: table or json")
	pinAddCmd.MarkFlagRequired("item-type")
	pinAddCmd.MarkFlagRequired("item-id")

	pinReorderCmd.Flags().StringSlice("item", nil, "Pinned item reorder as <pin-id>:<position>")
	pinReorderCmd.Flags().String("output", "json", "Output format: table or json")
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
	if outputFormat(cmd) == "json" {
		return cli.PrintJSON(os.Stdout, pins)
	}

	rows := make([][]string, 0, len(pins))
	for _, pin := range pins {
		rows = append(rows, []string{
			strVal(pin, "id"),
			strVal(pin, "item_type"),
			strVal(pin, "item_id"),
			strVal(pin, "title"),
			strVal(pin, "status"),
			strVal(pin, "position"),
		})
	}
	cli.PrintTable(os.Stdout, []string{"PIN ID", "TYPE", "ITEM ID", "TITLE", "STATUS", "POSITION"}, rows)
	return nil
}

func runPinAdd(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	itemType, _ := cmd.Flags().GetString("item-type")
	itemID, _ := cmd.Flags().GetString("item-id")

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/pins", map[string]any{"item_type": itemType, "item_id": itemID}, &result); err != nil {
		return fmt.Errorf("create pin: %w", err)
	}
	fmt.Fprintf(os.Stderr, "%s %s pinned.\n", itemType, truncateID(itemID))
	if outputFormat(cmd) == "table" {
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
		return fmt.Errorf("delete pin: %w", err)
	}
	fmt.Fprintf(os.Stderr, "%s %s unpinned.\n", args[0], truncateID(args[1]))
	return nil
}

func runPinReorder(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	items, _ := cmd.Flags().GetStringSlice("item")
	if len(items) == 0 {
		return fmt.Errorf("--item is required")
	}

	reordered := make([]map[string]any, 0, len(items))
	for _, item := range items {
		parts := strings.SplitN(item, ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid --item value %q; expected <pin-id>:<position>", item)
		}
		position, err := strconv.ParseFloat(parts[1], 64)
		if err != nil {
			return fmt.Errorf("invalid pin position %q", parts[1])
		}
		reordered = append(reordered, map[string]any{"id": parts[0], "position": position})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.PutJSON(ctx, "/api/pins/reorder", map[string]any{"items": reordered}, nil); err != nil {
		return fmt.Errorf("reorder pins: %w", err)
	}
	fmt.Fprintln(os.Stderr, "Pins reordered.")
	return nil
}
