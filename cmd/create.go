package cmd

import (
	"fmt"

	"github.com/parthsali/cly/internal/console"
	"github.com/spf13/cobra"
)

var (
	createPath     string
	createName     string
	createBackend  string
	createModel    string
	createChunk    int
)



var createCmd = &cobra.Command{
	Use:   "create [path]",
	Short: "Create an index — chunk → embed → upsert",
	Long: `Create a searchable index.

Chunks files under the given path, generates embeddings (unless --no-embed), 
and upserts them to the chosen vector backend (unless --no-upsert).

Control flags: --no-embed, --no-upsert, --rebuild

Example:
  cly index create ./ --name myrepo --backend faiss --embed-model jina-embeddings-v2-base-code`,
	Args: cobra.MaximumNArgs(1),
	
	RunE: func(cmd *cobra.Command, args []string) error {
		
		if len(args) > 0 && args[0] != "" {
			createPath = args[0]
		}

		
		opts := map[string]interface{}{
			"path":        createPath,
			"name":        createName,
			"backend":     createBackend,
			"embed_model": createModel,
			"chunk_size":  createChunk,
		}

		
		fmt.Println(console.InfoBold("Index create (summary):"))
		fmt.Println(console.InfoNormal(fmt.Sprintf("  Path       : %s", opts["path"])))
		fmt.Println(console.InfoNormal(fmt.Sprintf("  Name       : %s", opts["name"])))
		fmt.Println(console.InfoNormal(fmt.Sprintf("  Backend    : %s", opts["backend"])))
		fmt.Println(console.InfoNormal(fmt.Sprintf("  Embed model: %s", opts["embed_model"])))
		fmt.Println(console.InfoNormal(fmt.Sprintf("  Chunk size : %d", opts["chunk_size"]))) 

		fmt.Println()
		fmt.Println(console.WarnNormal("Note:"), console.InfoNormal("This command currently only parses flags and displays them."))
		fmt.Println(console.InfoNormal("Implement the indexing pipeline in the appropriate package and call it from this command when ready."))

		return nil
	},
}

func init() {
	indexCmd.AddCommand(createCmd)

	createCmd.Flags().StringVarP(&createPath, "path", "p", ".", "Path to index (default: current directory)")
	createCmd.Flags().StringVar(&createName, "name", "", "Index name / id (default: basename of path)")
	createCmd.Flags().StringVar(&createBackend, "backend", "faiss", "Vector backend: faiss|pg|memory")
	createCmd.Flags().StringVar(&createModel, "embed-model", "jina-embeddings-v2-base-code", "Embedding model to use (Ollama model name)")
	createCmd.Flags().IntVar(&createChunk, "chunk-size", 200, "Chunk size in words (default: 200)")
}
