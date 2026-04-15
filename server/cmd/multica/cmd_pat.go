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
	Short: "Create a personal access token",
	RunE:  runPATCreate,
}

var patRevokeCmd = &cobra.Command{
	Use:   "revoke <token-id>",
	Short: "Revoke a personal access token",
	Args:  exactArgs(1),
	RunE:  runPATRevoke,
}

func init() {
	patCmd.AddCommand(patListCmd)
	patCmd.AddCommand(patCreateCmd)
	patCmd.AddCommand(patRevokeCmd)

	patListCmd.Flags().String("output", "table", "Output format: table or json")

	patCreateCmd.Flags().String("name", "", "Token name")
	patCreateCmd.Flags().Int("expires-in-days", 0, "Optional expiration in days")
	patCreateCmd.Flags().String("output", "json", "Output format: table or json")
	patCreateCmd.MarkFlagRequired("name")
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
	if outputFormat(cmd) == "json" {
		return cli.PrintJSON(os.Stdout, tokens)
	}

	rows := make([][]string, 0, len(tokens))
	for _, token := range tokens {
		rows = append(rows, []string{
			strVal(token, "id"),
			strVal(token, "name"),
			strVal(token, "token_prefix"),
			strVal(token, "expires_at"),
			strVal(token, "last_used_at"),
			compactTimestamp(strVal(token, "created_at")),
		})
	}
	cli.PrintTable(os.Stdout, []string{"ID", "NAME", "PREFIX", "EXPIRES", "LAST USED", "CREATED"}, rows)
	return nil
}

func runPATCreate(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	name, _ := cmd.Flags().GetString("name")
	body := map[string]any{"name": name}
	if expiresInDays, _ := cmd.Flags().GetInt("expires-in-days"); expiresInDays > 0 {
		body["expires_in_days"] = expiresInDays
	}

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/tokens", body, &result); err != nil {
		return fmt.Errorf("create token: %w", err)
	}
	fmt.Fprintln(os.Stderr, "Personal access token created.")
	if outputFormat(cmd) == "table" {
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
