package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/multica-ai/multica/server/internal/cli"
)

func outputFormat(cmd *cobra.Command) string {
	output, _ := cmd.Flags().GetString("output")
	return output
}

func readContent(cmd *cobra.Command, contentFlag, stdinFlag string) (string, error) {
	content, _ := cmd.Flags().GetString(contentFlag)
	useStdin, _ := cmd.Flags().GetBool(stdinFlag)

	if content != "" && useStdin {
		return "", fmt.Errorf("--%s and --%s are mutually exclusive", contentFlag, stdinFlag)
	}
	if useStdin {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("read stdin: %w", err)
		}
		content = strings.TrimSuffix(string(data), "\n")
		if content == "" {
			return "", fmt.Errorf("stdin content is empty")
		}
	}
	if content == "" {
		return "", fmt.Errorf("--%s or --%s is required", contentFlag, stdinFlag)
	}
	return content, nil
}

func uploadAttachmentIDs(ctx context.Context, client *cli.APIClient, issueID string, attachments []string) ([]string, error) {
	var attachmentIDs []string
	for _, filePath := range attachments {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("read attachment %s: %w", filePath, err)
		}
		id, err := client.UploadFile(ctx, data, filePath, issueID)
		if err != nil {
			return nil, fmt.Errorf("upload attachment %s: %w", filePath, err)
		}
		attachmentIDs = append(attachmentIDs, id)
		fmt.Fprintf(os.Stderr, "Uploaded %s\n", filePath)
	}
	return attachmentIDs, nil
}

func truncateText(value string, max int) string {
	if max <= 0 || utf8.RuneCountInString(value) <= max {
		return value
	}
	runes := []rune(value)
	if max <= 3 {
		return string(runes[:max])
	}
	return string(runes[:max-3]) + "..."
}

func compactTimestamp(value string) string {
	if len(value) >= 16 {
		return value[:16]
	}
	return value
}

func boolVal(m map[string]any, key string) bool {
	v, ok := m[key]
	if !ok || v == nil {
		return false
	}
	b, _ := v.(bool)
	return b
}

func mapSliceVal(m map[string]any, key string) []map[string]any {
	raw, ok := m[key]
	if !ok || raw == nil {
		return nil
	}
	items, ok := raw.([]any)
	if !ok {
		return nil
	}
	result := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if mm, ok := item.(map[string]any); ok {
			result = append(result, mm)
		}
	}
	return result
}
