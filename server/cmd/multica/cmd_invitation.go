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

var inviteListCmd = &cobra.Command{
	Use:   "list",
	Short: "List pending invitations for the active workspace",
	RunE:  runInviteList,
}

var inviteMineCmd = &cobra.Command{
	Use:   "mine",
	Short: "List invitations addressed to you",
	RunE:  runInviteMine,
}

var inviteGetCmd = &cobra.Command{
	Use:   "get <invitation-id>",
	Short: "Get an invitation addressed to you",
	Args:  exactArgs(1),
	RunE:  runInviteGet,
}

var inviteCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a workspace invitation",
	RunE:  runInviteCreate,
}

var inviteRevokeCmd = &cobra.Command{
	Use:   "revoke <invitation-id>",
	Short: "Revoke a workspace invitation",
	Args:  exactArgs(1),
	RunE:  runInviteRevoke,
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
	inviteCmd.AddCommand(inviteListCmd)
	inviteCmd.AddCommand(inviteMineCmd)
	inviteCmd.AddCommand(inviteGetCmd)
	inviteCmd.AddCommand(inviteCreateCmd)
	inviteCmd.AddCommand(inviteRevokeCmd)
	inviteCmd.AddCommand(inviteAcceptCmd)
	inviteCmd.AddCommand(inviteDeclineCmd)

	inviteListCmd.Flags().String("output", "table", "Output format: table or json")
	inviteMineCmd.Flags().String("output", "table", "Output format: table or json")
	inviteGetCmd.Flags().String("output", "json", "Output format: table or json")

	inviteCreateCmd.Flags().String("email", "", "Invitee email")
	inviteCreateCmd.Flags().String("role", "member", "Invitee role: admin or member")
	inviteCreateCmd.Flags().String("output", "json", "Output format: table or json")
	inviteCreateCmd.MarkFlagRequired("email")

	inviteAcceptCmd.Flags().String("output", "json", "Output format: table or json")
}

func runInviteList(cmd *cobra.Command, _ []string) error {
	workspaceID, err := requireWorkspaceID(cmd)
	if err != nil {
		return err
	}
	return runInviteGetMany(cmd, "/api/workspaces/"+workspaceID+"/invitations", "list workspace invitations")
}

func runInviteMine(cmd *cobra.Command, _ []string) error {
	return runInviteGetMany(cmd, "/api/invitations", "list my invitations")
}

func runInviteGet(cmd *cobra.Command, args []string) error {
	return runInviteGetOne(cmd, "/api/invitations/"+args[0], "get invitation")
}

func runInviteCreate(cmd *cobra.Command, _ []string) error {
	workspaceID, err := requireWorkspaceID(cmd)
	if err != nil {
		return err
	}
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	email, _ := cmd.Flags().GetString("email")
	role, _ := cmd.Flags().GetString("role")
	var result map[string]any
	if err := client.PostJSON(ctx, "/api/workspaces/"+workspaceID+"/members", map[string]any{"email": email, "role": role}, &result); err != nil {
		return fmt.Errorf("create invitation: %w", err)
	}
	fmt.Fprintln(os.Stderr, "Invitation created.")
	if outputFormat(cmd) == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}

func runInviteRevoke(cmd *cobra.Command, args []string) error {
	workspaceID, err := requireWorkspaceID(cmd)
	if err != nil {
		return err
	}
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.DeleteJSON(ctx, "/api/workspaces/"+workspaceID+"/invitations/"+args[0]); err != nil {
		return fmt.Errorf("revoke invitation: %w", err)
	}
	fmt.Fprintln(os.Stderr, "Invitation revoked.")
	return nil
}

func runInviteAccept(cmd *cobra.Command, args []string) error {
	return runInvitePost(cmd, "/api/invitations/"+args[0]+"/accept", "Invitation accepted.")
}

func runInviteDecline(cmd *cobra.Command, args []string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.PostJSON(ctx, "/api/invitations/"+args[0]+"/decline", map[string]any{}, nil); err != nil {
		return fmt.Errorf("decline invitation: %w", err)
	}
	fmt.Fprintln(os.Stderr, "Invitation declined.")
	return nil
}

func runInviteGetMany(cmd *cobra.Command, path, action string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var invitations []map[string]any
	if err := client.GetJSON(ctx, path, &invitations); err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	if outputFormat(cmd) == "json" {
		return cli.PrintJSON(os.Stdout, invitations)
	}

	rows := make([][]string, 0, len(invitations))
	for _, invitation := range invitations {
		rows = append(rows, []string{
			strVal(invitation, "id"),
			strVal(invitation, "invitee_email"),
			strVal(invitation, "role"),
			strVal(invitation, "status"),
			strVal(invitation, "workspace_name"),
			strVal(invitation, "inviter_name"),
			compactTimestamp(strVal(invitation, "expires_at")),
		})
	}
	cli.PrintTable(os.Stdout, []string{"ID", "EMAIL", "ROLE", "STATUS", "WORKSPACE", "INVITER", "EXPIRES"}, rows)
	return nil
}

func runInviteGetOne(cmd *cobra.Command, path, action string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var invitation map[string]any
	if err := client.GetJSON(ctx, path, &invitation); err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	if outputFormat(cmd) == "table" {
		cli.PrintTable(os.Stdout, []string{"FIELD", "VALUE"}, [][]string{
			{"id", strVal(invitation, "id")},
			{"workspace_id", strVal(invitation, "workspace_id")},
			{"workspace_name", strVal(invitation, "workspace_name")},
			{"invitee_email", strVal(invitation, "invitee_email")},
			{"role", strVal(invitation, "role")},
			{"status", strVal(invitation, "status")},
		})
		return nil
	}
	return cli.PrintJSON(os.Stdout, invitation)
}

func runInvitePost(cmd *cobra.Command, path, message string) error {
	client, err := newAPIClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var result map[string]any
	if err := client.PostJSON(ctx, path, map[string]any{}, &result); err != nil {
		return fmt.Errorf("invitation action: %w", err)
	}
	fmt.Fprintln(os.Stderr, message)
	if outputFormat(cmd) == "table" {
		return nil
	}
	return cli.PrintJSON(os.Stdout, result)
}
