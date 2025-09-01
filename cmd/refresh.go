package cmd

import (
	"fmt"
	"os"

	"github.com/parthsali/cly/internal/console"
	"github.com/spf13/cobra"
)

var (
	refreshId string
)

var refreshCmd = &cobra.Command{
	Use:   "refresh [path|id]",
	Short: "Refresh an index — re-chunk, re-embed, and upsert changes",
	Long: `Incrementally refresh a searchable index.

Finds changed files in the given path (or by index ID), re-chunks and re-embeds
only the modified content, and upserts the diffs into the chosen vector backend.

Example:
  cly index refresh ./myrepo
  cly index refresh --id myrepo-id --backend faiss`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if refreshId != "" && len(args) == 1 {
			fmt.Println(console.WarnNormal("Both --id and path provided; using --id and ignoring path"))
		}

		if refreshId != "" {
			
			fmt.Println(console.InfoNormal(fmt.Sprintf("Refreshing index by ID: %s", refreshId)))
			return nil
		}

		
		if len(args) == 1 {
			path := args[0]

			info, err := os.Stat(path)
			if err != nil {
				return fmt.Errorf("invalid path '%s': %w", path, err)
			}
			if !info.IsDir() {
				return fmt.Errorf("path must be a directory: %s", path)
			}

		
			fmt.Println(console.InfoNormal(fmt.Sprintf("Refreshing index at path: %s", path)))
			return nil
		}

		return fmt.Errorf("must provide either a path argument or --id flag (see 'cly index refresh --help')")
	},
}

func init() {
	indexCmd.AddCommand(refreshCmd)
	refreshCmd.Flags().StringVarP(&refreshId, "id", "i", "", "Index ID to refresh (alternative to path)")
}
