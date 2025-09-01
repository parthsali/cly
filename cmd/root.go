package cmd

import (
	"os"

	"github.com/parthsali/cly/internal/console"
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "cly",
	Short: console.InfoBold("cly — your local-first, CLI-native code assistant"),
	Long: console.InfoNormal(`cly is a compact, developer-focused command-line tool that helps you ask questions, design systems, generate and debug code, and build searchable knowledge from your repositories — all using local LLMs (via Ollama) and local vector search. It is intentionally built to feel like a traditional Unix tool: fast to type, scriptable, and predictable, while providing modern RAG and agent features for real engineering workflows.

Philosophy
  • Local-first & private: models, embeddings, and indexes live on your machine by default. No cloud lock-in.
  • Minimal & discoverable: short, consistent commands (e.g. "cly ask", "cly gen", "cly debug") make it easy to integrate into shells, scripts, and CI.
  • Power & ergonomics: sensible defaults for new users plus low-level primitives for power users (chunk, embed, upsert, vect management).
  • Extensible: modular pipeline (chunk → embed → vect → retrieve → generate) so you can swap embedding models, vector stores, or orchestration backends.

Core modes
  • Orchestrator  — large tasks into small actionable subtasks and produce a plan.
  • Architect     — produce scalable design or high-level system architecture.
  • Code          — generate code scaffolding, libraries, or examples.
  • Ask           — direct Q&A over active indexes and LLM context.
  • Debug         — analyze code, surface probable fixes, and optionally generate patches.

What cly does (high level)
  1. Manage LLMs (list, pull, set default) by wrapping Ollama so you can use models like qwen, codellama, gpt-oss seamlessly.
  2. Build repo indexes (chunk source files, store metadata).
  3. Create embeddings for chunks and persist them to a vector backend (local FAISS/Chroma or Postgres+pgvector).
  4. Retrieve relevant snippets for RAG and feed them to chosen LLMs.
  5. Provide common developer flows: generate, ask, debug, plan, and run agent tools (filesystem, shell, HTTP).
  6. Optional lightweight web UI for visual exploration ("cly ui").

Storage & defaults
  • Config file: $CONFIG_HOME/cly/config.yaml (fallback: ~/.config/cly/config.yaml)
  • Data & indexes: $DATA_HOME/cly/ (fallback: ~/.local/share/cly/)
  • Default UI port: 3000 (configurable via "cly config set ui.port <n>")
  • Default vector backends supported: "faiss" (local), "chroma" (local), "pgvector" (Postgres)

Privacy & safety notes
  • By default, all processing occurs locally when you use local models via Ollama. If you choose an external embedding or LLM endpoint, check your config; cly will log that you opted into remote services.
  • Index metadata records provenance (file path, commit hash, chunk-range, embedding model) so retrieval is auditable.

Examples
  # Quick Q&A using the default LLM and index
  cly ask 'How can I make my Go HTTP handler concurrent-safe?'

  # Generate a new REST handler in Go
  cly gen 'Generate a Go HTTP REST handler for user creation' --lang go

  # Create everything in one command (chunk -> embed -> upsert)
  cly index create ./ --name myrepo

  # Rebuild embeddings with a different model and upsert to Postgres
  cly embed create myrepo --model all-MiniLM-L6-v2 --upsert --backend pg

  # Manage LLMs (wraps Ollama)
  cly llm pull qwen2.5-coder:7b
  cly llm use qwen2.5-coder:7b

  # Launch the optional UI
  cly ui --port 3000

Troubleshooting & tooling
  • "cly doctor" runs quick environment checks (Ollama availability, embeddings backend connectivity, disk space).
  • "cly rag test '<query>' --index myrepo" shows which chunks were retrieved and why — invaluable when tuning chunk size and embedding models.
  • Use "cly config get" / "cly config set" to inspect and change runtime behavior.

Extensibility
  • CLI-first design lets you script cly commands inside CI, editor tasks, or other automation.
  • Plugins or connectors can add new embedding models, vector backends, or tool integrations (STT, debuggers, MCP clients).

Getting started
  1. Install Ollama and ensure it is available on your PATH (or configure the path in "cly config").
  2. Pull a model: "cly llm pull qwen2.5-coder:7b"
  3. Set default model: "cly llm use qwen2.5-coder:7b"
  4. Create index for your project: "cly index create ./ --name myrepo"
  5. Ask: "cly ask 'How do I wire up migrations?'"

Contributing & feedback
  • cly is intended to be small, testable, and hackable. Contributions that improve UX, make defaults safer, or add robust instrumentation are most welcome. See CONTRIBUTING.md for coding standards and release guidelines.

For complete command reference and examples, run:
  cly help`),
}


func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
  

  // Custom help template: headers are bold, inner lines use InfoNormal
	rootCmd.SetHelpTemplate(
	console.InfoBold("Usage:\n") +
		console.InfoNormal("  {{.UseLine}}\n\n") +

		"{{if .Long}}" +
			console.InfoBold("Description:\n") +
			console.InfoNormal("  {{.Long}}\n\n") +
		"{{end}}" +

		"{{if .Example}}" +
			console.InfoBold("Examples:\n") +
			console.InfoNormal("  {{.Example}}\n\n") +
		"{{end}}" +

		"{{if .HasLocalFlags}}" +
			console.InfoBold("Flags:\n") +
			console.InfoNormal("{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}\n\n") +
		"{{end}}" +

		"{{if .HasInheritedFlags}}" +
			console.InfoBold("Global Flags:\n") +
			console.InfoNormal("{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}\n") +
		"{{end}}",
)
}


