package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

var patCmd = &cobra.Command{
	Use:   "pat",
	Short: "Manage personal access tokens",
}

var patListCmd = &cobra.Command{
	Use:   "list",
	Short: "List personal access tokens",
	RunE:  runPATList,
}

var patCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new personal access token",
	RunE:  runPATCreate,
}

var patRevokeCmd = &cobra.Command{
	Use:   "revoke <id>",
	Short: "Revoke a personal access token",
	Args:  exactArgs(1),
	RunE:  runPATRevoke,
}

func init() {
	patCmd.AddCommand(patListCmd)
	patCmd.AddCommand(patCreateCmd)
	patCmd.AddCommand(patRevokeCmd)

	// pat list
	patListCmd.Flags().String("output", "table", "Output format: table or json")

	// pat create
	patCreateCmd.Flags().String("name", "", "Token name (required)")
	patCreateCmd.Flags().Int("expires-in-days", 0, "Number of days until expiration (0 = no expiration)")
	patCreateCmd.Flags().String("output", "json", "Output format: table or json")

	// pat revoke
	patRevokeCmd.Flags().String("output", "json", "Output format: table or json")
}

func runPATList(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var tokens []map[string]any
	if err := client.GetJSON(ctx, "/api/tokens", &tokens); err != nil {
		return fmt.Errorf("list tokens: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, tokens)
	}

	headers := []string{"ID", "NAME", "TOKEN PREFIX", "EXPIRES AT", "LAST USED", "CREATED"}
	rows := make([][]string, 0, len(tokens))
	for _, t := range tokens {
		expiresAt := strVal(t, "expires_at")
		if len(expiresAt) >= 10 {
			expiresAt = expiresAt[:10]
		}
		lastUsed := strVal(t, "last_used_at")
		if len(lastUsed) >= 10 {
			lastUsed = lastUsed[:10]
		}
		created := strVal(t, "created_at")
		if len(created) >= 10 {
			created = created[:10]
		}
		rows = append(rows, []string{
			truncateID(strVal(t, "id")),
			strVal(t, "name"),
			strVal(t, "token_prefix"),
			expiresAt,
			lastUsed,
			created,
		})
	}
	cli.PrintTable(os.Stdout, headers, rows)
	return nil
}

func runPATCreate(cmd *cobra.Command, _ []string) error {
	name, _ := cmd.Flags().GetString("name")
	if name == "" {
		return fmt.Errorf("--name is required")
	}

	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	body := map[string]any{"name": name}
	if v, _ := cmd.Flags().GetInt("expires-in-days"); v > 0 {
		body["expires_in_days"] = v
	}

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/tokens", body, &result); err != nil {
		return fmt.Errorf("create token: %w", err)
	}

	token := strVal(result, "token")
	if token != "" {
		fmt.Fprintln(os.Stderr, "Token created. Save this value — it will not be shown again:")
		fmt.Fprintln(os.Stdout, token)
		return nil
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		headers := []string{"ID", "NAME", "TOKEN PREFIX"}
		rows := [][]string{{
			truncateID(strVal(result, "id")),
			strVal(result, "name"),
			strVal(result, "token_prefix"),
		}}
		cli.PrintTable(os.Stdout, headers, rows)
		return nil
	}

	return cli.PrintJSON(os.Stdout, result)
}

func runPATRevoke(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.DeleteJSON(ctx, "/api/tokens/"+args[0]); err != nil {
		return fmt.Errorf("revoke token: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Token %s revoked.\n", truncateID(args[0]))
	return nil
}
