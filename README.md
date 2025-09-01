## Cly folder structure

```
cly/
├─ cmd/                               # Cobra entrypoints (thin; no business logic here)
│  ├─ cly/                            # final binary: `cly`
│  │  └─ main.go
│  └─ internalcmd/                    # optional: share rootCmd across binaries
│     ├─ root.go                      # root command, PersistentPreRun, global flags
│     ├─ version.go
│     ├─ ask.go
│     ├─ gen.go                       # aka generate
│     ├─ debug.go
│     ├─ plan.go
│     ├─ ui.go
│     ├─ llm/
│     │  ├─ list.go
│     │  ├─ pull.go
│     │  ├─ use.go
│     │  ├─ info.go
│     │  └─ remove.go
│     ├─ index/
│     │  ├─ create.go
│     │  ├─ refresh.go
│     │  ├─ list.go
│     │  ├─ delete.go
│     │  ├─ info.go
│     │  └─ chunk.go                  # low-level primitive (optional)
│     ├─ embed/
│     │  ├─ create.go
│     │  └─ delete.go
│     ├─ vect/
│     │  ├─ start.go
│     │  ├─ upsert.go
│     │  ├─ pg_init.go
│     │  └─ pg_test.go
│     ├─ tools/
│     │  ├─ list.go
│     │  └─ run.go
│     ├─ stt/
│     │  └─ transcribe.go
│     ├─ rag/
│     │  └─ test.go
│     ├─ history/
│     │  ├─ list.go
│     │  └─ clear.go
│     ├─ config/
│     │  ├─ get.go
│     │  └─ set.go
│     └─ doctor.go
│
├─ internal/                          # app logic; importable only by this module
│  ├─ app/                            # orchestration facades used by commands
│  │  ├─ app.go                       # wires services; holds config/env
│  │  ├─ flows_ask.go
│  │  ├─ flows_gen.go
│  │  ├─ flows_debug.go
│  │  └─ flows_plan.go
│  ├─ config/
│  │  ├─ config.go                    # typed config model + defaults
│  │  └─ xdg_paths.go                 # resolves $XDG_* dirs
│  ├─ console/
│  │  ├─ style.go                     # color/theme (fatih/color or lipgloss)
│  │  └─ prompt.go                    # interactive prompts, spinners, progress
│  ├─ version/
│  │  └─ version.go                   # Version, Commit, Date (ldflags)
│  ├─ llm/
│  │  ├─ ollama_client.go             # HTTP client for Ollama
│  │  ├─ registry.go                  # list/search remote models
│  │  ├─ manager.go                   # list/pull/use/remove abstraction
│  │  └─ chat.go                      # chat/completions wrapper (OpenAI-compat)
│  ├─ index/
│  │  ├─ chunker.go                   # code/text chunking strategies
│  │  ├─ metadata.go
│  │  └─ store.go                     # index metadata store (BoltDB/SQLite/JSON)
│  ├─ embed/
│  │  ├─ model.go                     # interface + adapters (local, remote)
│  │  └─ runner.go
│  ├─ vect/                           # vector backends (local/pg)
│  │  ├─ faiss/                       # or chroma/annoy/hnswlib binding
│  │  │  └─ faiss.go
│  │  ├─ pg/                          # Postgres + pgvector
│  │  │  ├─ schema.sql
│  │  │  └─ pgvector.go
│  │  └─ repository.go                # common interface (Upsert/Search/etc.)
│  ├─ rag/
│  │  ├─ retrieve.go                  # NN search + filters
│  │  ├─ rank.go                      # re-ranking, hybrid search
│  │  └─ assemble.go                  # prompt assembly with context
│  ├─ tools/
│  │  ├─ runner.go                    # tool registry & invocation
│  │  ├─ tool_shell.go
│  │  ├─ tool_http.go
│  │  └─ tool_fs.go
│  ├─ stt/
│  │  └─ stt.go                       # whisper.cpp or faster-whisper wrapper
│  ├─ history/
│  │  ├─ store.go                     # SQLite/Bolt history
│  │  └─ model.go
│  └─ ui/
│     ├─ server.go                    # start web UI (http://localhost:<port>)
│     └─ api.go                       # REST/WS endpoints to talk to the CLI core
│
├─ pkg/                               # OPTIONAL: exported libs (if others will import)
│  └─ clyapi/                         # public API if you want extensions/plugins
│     └─ clyapi.go
│
├─ webui/                             # optional web UI (if using React/Svelte)
│  ├─ package.json
│  ├─ src/
│  └─ dist/
│
├─ scripts/                           # helper scripts for dev/CI
│  ├─ dev.sh
│  ├─ release.sh
│  └─ completions.sh                  # generate shell completions
│
├─ migrations/                        # DB schema migrations (pgvector, history)
│  └─ 0001_init.sql
│
├─ configs/                           # example config & presets
│  ├─ config.example.yaml
│  └─ prompts/                        # prompt templates (cursor-style, etc.)
│     ├─ code_gen.tmpl
│     ├─ debug.tmpl
│     └─ ask.tmpl
│
├─ testdata/                          # fixtures for chunking/embeddings etc.
│
├─ .github/
│  ├─ workflows/
│  │  ├─ ci.yml                       # build + lint + tests
│  │  └─ release.yml                  # goreleaser
│  └─ ISSUE_TEMPLATE.md
│
├─ docs/                              # user docs, design notes
│  ├─ cli.md
│  ├─ indexing.md
│  └─ architecture.md
│
├─ build/                             # packaging, installers, brew formula, etc.
│  ├─ docker/
│  │  └─ Dockerfile
│  └─ man/                            # manpages if you generate them
│     └─ cly.1
│
├─ .editorconfig
├─ .golangci.yml
├─ .gitignore
├─ g
```
