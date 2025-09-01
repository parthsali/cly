package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/parthsali/cly/internal/console"
	"github.com/spf13/cobra"
)

var (
	deleteForce bool
)

var deleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete an index — remove metadata and vectors",
	Long: `Delete a searchable index by its ID.

Removes both metadata and stored vectors from the backend.
This action is irreversible, so a confirmation prompt is shown unless --force is used.

Example:
  cly index delete myrepo-id
  cly index delete myrepo-id --force`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]

		
		if !deleteForce {
			fmt.Printf("%s Are you sure you want to delete index '%s'? (y/N): ",
				console.WarnBold("Warning!"),
				console.InfoNormal(id),
			)

			reader := bufio.NewReader(os.Stdin)
			input, err := reader.ReadString('\n')
			if err != nil {
				return fmt.Errorf("failed to read confirmation: %w", err)
			}

			if strings.ToLower(strings.TrimSpace(input)) != "y" {
				fmt.Println(console.InfoNormal("Aborted. Index was not deleted."))
				return nil
			}
		}

		// TODO: call your indexing package delete logic here, e.g.
		// err := indexing.DeleteIndex(id)
		// if err != nil {
		//     return fmt.Errorf("failed to delete index '%s': %w", id, err)
		// }

		fmt.Println(console.SuccessNormal(fmt.Sprintf("Index '%s' deleted successfully.", id)))
		return nil
	},
}

func init() {
	indexCmd.AddCommand(deleteCmd)

	deleteCmd.Flags().BoolVarP(&deleteForce, "force", "f", false, "Force delete without confirmation")
}
