package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

var inviteCmd = &cobra.Command{
	Use:   "invite",
	Short: "Manage workspace invitations",
}

var inviteCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Invite a user to the workspace",
	RunE:  runInviteCreate,
}

var inviteListCmd = &cobra.Command{
	Use:   "list",
	Short: "List pending workspace invitations",
	RunE:  runInviteList,
}

var inviteRevokeCmd = &cobra.Command{
	Use:   "revoke <invitation-id>",
	Short: "Revoke a workspace invitation",
	Args:  exactArgs(1),
	RunE:  runInviteRevoke,
}

var inviteMineCmd = &cobra.Command{
	Use:   "mine",
	Short: "List my pending invitations",
	RunE:  runInviteMine,
}

var inviteGetCmd = &cobra.Command{
	Use:   "get <invitation-id>",
	Short: "Get invitation details",
	Args:  exactArgs(1),
	RunE:  runInviteGet,
}

var inviteAcceptCmd = &cobra.Command{
	Use:   "accept <invitation-id>",
	Short: "Accept an invitation",
	Args:  exactArgs(1),
	RunE:  runInviteAccept,
}

var inviteDeclineCmd = &cobra.Command{
	Use:   "decline <invitation-id>",
	Short: "Decline an invitation",
	Args:  exactArgs(1),
	RunE:  runInviteDecline,
}

func init() {
	inviteCmd.AddCommand(inviteCreateCmd)
	inviteCmd.AddCommand(inviteListCmd)
	inviteCmd.AddCommand(inviteRevokeCmd)
	inviteCmd.AddCommand(inviteMineCmd)
	inviteCmd.AddCommand(inviteGetCmd)
	inviteCmd.AddCommand(inviteAcceptCmd)
	inviteCmd.AddCommand(inviteDeclineCmd)

	// invite create
	inviteCreateCmd.Flags().String("email", "", "Invitee email address (required)")
	inviteCreateCmd.Flags().String("role", "", "Role to assign: admin or member (required)")
	inviteCreateCmd.Flags().String("output", "json", "Output format: table or json")

	// invite list
	inviteListCmd.Flags().String("output", "table", "Output format: table or json")

	// invite mine
	inviteMineCmd.Flags().String("output", "table", "Output format: table or json")

	// invite get
	inviteGetCmd.Flags().String("output", "json", "Output format: table or json")

	// invite accept
	inviteAcceptCmd.Flags().String("output", "json", "Output format: table or json")
}

// ---------------------------------------------------------------------------
// Workspace-scoped commands (require workspace ID)
// ---------------------------------------------------------------------------

func runInviteCreate(cmd *cobra.Command, _ []string) error {
	email, _ := cmd.Flags().GetString("email")
	if email == "" {
		return fmt.Errorf("--email is required")
	}
	role, _ := cmd.Flags().GetString("role")
	if role == "" {
		return fmt.Errorf("--role is required (admin or member)")
	}

	wsID, err := requireWorkspaceID(cmd)
	if err != nil {
		return err
	}

	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	body := map[string]any{
		"email": email,
		"role":  role,
	}

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/workspaces/"+wsID+"/members", body, &result); err != nil {
		return fmt.Errorf("create invitation: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Invitation sent to %s.\n", email)

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		headers := []string{"ID", "EMAIL", "ROLE", "STATUS"}
		rows := [][]string{{
			truncateID(strVal(result, "id")),
			strVal(result, "invitee_email"),
			strVal(result, "role"),
			strVal(result, "status"),
		}}
		cli.PrintTable(os.Stdout, headers, rows)
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runInviteList(cmd *cobra.Command, _ []string) error {
	wsID, err := requireWorkspaceID(cmd)
	if err != nil {
		return err
	}

	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var invitations []map[string]any
	if err := client.GetJSON(ctx, "/api/workspaces/"+wsID+"/invitations", &invitations); err != nil {
		return fmt.Errorf("list invitations: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, invitations)
	}

	headers := []string{"ID", "EMAIL", "ROLE", "STATUS", "INVITER", "EXPIRES AT"}
	rows := make([][]string, 0, len(invitations))
	for _, inv := range invitations {
		expiresAt := strVal(inv, "expires_at")
		if len(expiresAt) >= 10 {
			expiresAt = expiresAt[:10]
		}
		rows = append(rows, []string{
			truncateID(strVal(inv, "id")),
			strVal(inv, "invitee_email"),
			strVal(inv, "role"),
			strVal(inv, "status"),
			strVal(inv, "inviter_name"),
			expiresAt,
		})
	}
	cli.PrintTable(os.Stdout, headers, rows)
	return nil
}

func runInviteRevoke(cmd *cobra.Command, args []string) error {
	wsID, err := requireWorkspaceID(cmd)
	if err != nil {
		return err
	}

	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.DeleteJSON(ctx, "/api/workspaces/"+wsID+"/invitations/"+args[0]); err != nil {
		return fmt.Errorf("revoke invitation: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Invitation %s revoked.\n", truncateID(args[0]))
	return nil
}

// ---------------------------------------------------------------------------
// User-scoped commands (no workspace ID required)
// ---------------------------------------------------------------------------

func runInviteMine(cmd *cobra.Command, _ []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var invitations []map[string]any
	if err := client.GetJSON(ctx, "/api/invitations", &invitations); err != nil {
		return fmt.Errorf("list my invitations: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "json" {
		return cli.PrintJSON(os.Stdout, invitations)
	}

	headers := []string{"ID", "WORKSPACE", "ROLE", "STATUS", "INVITER", "EXPIRES AT"}
	rows := make([][]string, 0, len(invitations))
	for _, inv := range invitations {
		expiresAt := strVal(inv, "expires_at")
		if len(expiresAt) >= 10 {
			expiresAt = expiresAt[:10]
		}
		rows = append(rows, []string{
			truncateID(strVal(inv, "id")),
			strVal(inv, "workspace_name"),
			strVal(inv, "role"),
			strVal(inv, "status"),
			strVal(inv, "inviter_name"),
			expiresAt,
		})
	}
	cli.PrintTable(os.Stdout, headers, rows)
	return nil
}

func runInviteGet(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var invitation map[string]any
	if err := client.GetJSON(ctx, "/api/invitations/"+args[0], &invitation); err != nil {
		return fmt.Errorf("get invitation: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		headers := []string{"ID", "WORKSPACE", "ROLE", "STATUS", "INVITER", "EMAIL"}
		rows := [][]string{{
			truncateID(strVal(invitation, "id")),
			strVal(invitation, "workspace_name"),
			strVal(invitation, "role"),
			strVal(invitation, "status"),
			strVal(invitation, "inviter_name"),
			strVal(invitation, "inviter_email"),
		}}
		cli.PrintTable(os.Stdout, headers, rows)
		return nil
	}
	return cli.PrintJSON(os.Stdout, invitation)
}

func runInviteAccept(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.PostJSON(ctx, "/api/invitations/"+args[0]+"/accept", nil, &result); err != nil {
		return fmt.Errorf("accept invitation: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Invitation accepted.\n")

	output, _ := cmd.Flags().GetString("output")
	if output == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runInviteDecline(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.PostJSON(ctx, "/api/invitations/"+args[0]+"/decline", nil, nil); err != nil {
		return fmt.Errorf("decline invitation: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Invitation %s declined.\n", truncateID(args[0]))
	return nil
}
