package cmd

import (
	"strings"

	"github.com/mattt/asana-cli/internal/asana"
	"github.com/mattt/asana-cli/internal/output"
	"github.com/spf13/cobra"
)

func writeJSON(cmd *cobra.Command, value any) error {
	return output.WriteJSONFiltered(cmd.OutOrStdout(), value, currentJSONFields())
}

func resolveIdentifier(input string, expected asana.ResourceType) string {
	trimmed := strings.TrimSpace(input)
	resourceType, gid, err := asana.ParseResourceFromURL(trimmed)
	if err == nil && resourceType == expected {
		return gid
	}
	return trimmed
}
