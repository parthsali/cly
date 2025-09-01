package cmd

import (
	"fmt"

	"github.com/parthsali/cly/internal/console"
	"github.com/spf13/cobra"
)

// listCmd shows all indexes
var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List indexes — show all stored indexes and metadata",
	Long: `List all searchable indexes currently available.

Displays index Name, ID, backend, size, and other metadata (if available).

Example:
  cly index list
  cly index ls`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// TODO: replace with real indexing package call
		// indexes, err := indexing.ListIndexes()
		// if err != nil {
		//     return fmt.Errorf("failed to list indexes: %w", err)
		// }

		// Dummy data for now
		indexes := []struct {
			Name    string
			ID      string
			Backend string
			Size    int
		}{
			{"My Repo", "myrepo-id", "faiss", 1200},
			{"Playground", "playground-id", "pg", 850},
		}

		if len(indexes) == 0 {
			fmt.Println(console.InfoNormal("No indexes found."))
			return nil
		}

		fmt.Println(console.TitleBold("Available Indexes:"))
		for _, idx := range indexes {
			fmt.Printf("  %s [%s] (backend: %s, vectors: %d)\n",
				console.InfoBold(idx.Name),
				console.InfoNormal(idx.ID),
				idx.Backend,
				idx.Size,
			)
		}

		return nil
	},
}

func init() {
	indexCmd.AddCommand(listCmd)
}
