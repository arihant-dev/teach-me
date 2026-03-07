# Teach Me — Task List

> Status legend: `[ ]` pending · `[~]` in progress · `[x]` done · `[!]` blocked

Tasks are grouped into phases. Each phase should be mostly complete before the next begins.
Update this file with every meaningful change: mark tasks done, add discovered subtasks, note blockers.

---

## Phase 1 — Project Foundation

> Goal: A working skeleton that compiles, has a sensible structure, and can load config.

- [x] **P1.1** Initialise Go module (`go mod init github.com/arihant-dev/teach-me`)
- [x] **P1.2** Create directory skeleton matching the structure in `README.md`
- [x] **P1.3** Write `Makefile` with targets: `build`, `test`, `lint`, `web-build`, `dev`, `clean`
- [x] **P1.4** Set up `cmd/teachme/main.go` with [Cobra](https://github.com/spf13/cobra) CLI root command
- [x] **P1.5** Implement `internal/config` package
  - [x] P1.5a Define config struct (TOML-tagged)
  - [x] P1.5b Load from `~/.teachme/config.toml` with sensible defaults
  - [x] P1.5c `teach-me config set <key> <value>` subcommand
  - [x] P1.5d `teach-me config show` subcommand
- [x] **P1.6** Initialise Node/npm workspace inside `web/` (Vite + React + TypeScript, manual scaffold)
- [x] **P1.7** Add `.gitignore`, `LICENSE`, and `CONTRIBUTING.md` stubs
- [x] **P1.8** Docker setup
  - [x] P1.8a Multi-stage `Dockerfile` (build web → build Go → minimal runtime image)
  - [x] P1.8b `docker-compose.yml` with `dev` service (volume-mounted source, hot reload) and `app` service
- [x] **P1.9** CI skeleton (GitHub Actions): `go vet`, `go test ./...`, `npm run build`

---

## Phase 2 — LLM Abstraction Layer

> Goal: Any part of the app can call `provider.Complete(ctx, req)` and get a streaming response without knowing which LLM is backing it.

- [x] **P2.1** Define `internal/llm/provider.go`
  - [x] P2.1a `Provider` interface: `Complete(ctx, Request) (Stream, error)`
  - [x] P2.1b `Request` struct: model, messages, temperature, max tokens
  - [x] P2.1c `Stream` interface: `Next() (Chunk, error)`, `Close()`
  - [x] P2.1d `Chunk` struct: delta text, finish reason, usage (optional)
- [ ] **P2.2** OpenAI provider (`internal/llm/openai/`)
  - [ ] P2.2a HTTP client using `chat/completions` with `stream: true`
  - [ ] P2.2b Parse SSE stream into `Chunk` values
  - [ ] P2.2c Model list: `gpt-4o`, `gpt-4o-mini`, `gpt-4-turbo`
  - [ ] P2.2d Unit tests with a mock HTTP server
- [ ] **P2.3** Anthropic provider (`internal/llm/anthropic/`)
  - [ ] P2.3a HTTP client using Messages API with streaming
  - [ ] P2.3b Parse Anthropic SSE event types into `Chunk` values
  - [ ] P2.3c Model list: `claude-3-5-sonnet-20241022`, `claude-3-haiku-20240307`
  - [ ] P2.3d Unit tests with a mock HTTP server
- [ ] **P2.4** Provider factory: instantiate by config `llm.provider` string
- [ ] **P2.5** `teach-me llm test` subcommand — sends "Hello" and streams back the response (manual smoke test)

---

## Phase 3 — Chunker and Prompt Pipeline

> Goal: Take a Markdown file or directory, split it into context-sized passages, and assemble a ready-to-send prompt.

- [ ] **P3.1** `internal/chunker` package
  - [ ] P3.1a Accept a file path or directory path; walk and collect `.md` files
  - [ ] P3.1b Parse Markdown: strip front matter, preserve heading hierarchy as metadata
  - [ ] P3.1c Split into chunks respecting `config.session.chunk_size` (token-approximate via word count heuristic — avoid adding a full tokeniser dependency)
  - [ ] P3.1d Overlap chunks by `config.session.chunk_overlap` words to preserve context across boundaries
  - [ ] P3.1e Return `[]Chunk{Text string, Source string, Heading string}`
  - [ ] P3.1f Unit tests covering single file, directory, and edge cases (empty file, no headings)
- [ ] **P3.2** `internal/pipeline` package
  - [ ] P3.2a `Pipeline` struct: holds provider + system prompt template
  - [ ] P3.2b `BuildPrompt(mode, chunks, userInstruction) []Message` — assembles system + context + task messages
  - [ ] P3.2c System prompt templates per mode (MCQ, FITB, short answer, true/false, Socratic)
  - [ ] P3.2d Respect model context window: truncate / select most relevant chunks if total exceeds limit
  - [ ] P3.2e Unit tests: verify prompt structure and truncation logic

---

## Phase 4 — Quiz Engine

> Goal: Generate, present, and evaluate all question types; support exam (timed) mode.

- [ ] **P4.1** Define shared types in `internal/quiz/types.go`
  - [ ] P4.1a `Question` interface: `ID`, `Type`, `Prompt`, `Render() string`
  - [ ] P4.1b `Answer` struct: raw user input, timestamp
  - [ ] P4.1c `Evaluation` struct: correct bool, score float, explanation string
  - [ ] P4.1d `SessionConfig` struct: mode, number of questions, time limit (0 = unlimited), source path
- [ ] **P4.2** MCQ mode (`internal/quiz/modes/mcq.go`)
  - [ ] P4.2a Prompt template requesting structured JSON output: question + 4 options + correct index + explanation
  - [ ] P4.2b Parser: validate and deserialize LLM output into `[]MCQQuestion`
  - [ ] P4.2c Evaluator: compare user choice to correct index
- [ ] **P4.3** Fill-in-the-blank mode
  - [ ] P4.3a Prompt template requesting blanked sentences + answers
  - [ ] P4.3b Parser
  - [ ] P4.3c Evaluator: exact match first; if fail, ask LLM to judge equivalence
- [ ] **P4.4** Short answer mode
  - [ ] P4.4a Prompt template requesting question + model answer + rubric
  - [ ] P4.4b Evaluator: submit user answer + model answer + rubric back to LLM for scoring
- [ ] **P4.5** True/false mode
  - [ ] P4.5a Prompt template requesting statement + verdict + explanation
  - [ ] P4.5b Parser + evaluator
- [ ] **P4.6** Exam mode (`internal/quiz/modes/exam.go`)
  - [ ] P4.6a Config: mix of modes, total questions, time limit in seconds
  - [ ] P4.6b Timer implementation (count-down, stored in session state)
  - [ ] P4.6c Score aggregation and summary report
- [ ] **P4.7** `internal/quiz/generator.go`: orchestrator that routes to the correct mode, calls pipeline, streams output, and returns a `[]Question`
- [ ] **P4.8** Integration tests: mock provider returning known JSON, assert correct parse + evaluation

---

## Phase 5 — Socratic Engine

> Goal: An interactive back-and-forth where the LLM guides the user to understanding through questions, not direct answers.

- [ ] **P5.1** `internal/socratic` package
  - [ ] P5.1a System prompt template: persona, instructions (never give answers directly, ask guiding questions, acknowledge correct reasoning)
  - [ ] P5.1b `Session` struct: message history, topic, source chunks, turn count
  - [ ] P5.1c `Turn(userMessage string) Stream` — appends to history, calls pipeline, streams response
  - [ ] P5.1d Session exit: produce a summary of what the user got right and what to revisit
- [ ] **P5.2** Unit tests: seed a session with a known history, verify prompt construction

---

## Phase 6 — Storage (SQLite)

> Goal: Sessions, scores, and history survive process restarts.

- [ ] **P6.1** Add `modernc.org/sqlite` dependency (pure Go, no CGO)
- [ ] **P6.2** `internal/storage` package
  - [ ] P6.2a Schema: `sessions`, `questions`, `answers`, `evaluations` tables
  - [ ] P6.2b Auto-migrate on startup (simple version table, not a full migration framework)
  - [ ] P6.2c CRUD for session lifecycle: create, update status, close
  - [ ] P6.2d Save each question + answer + evaluation within a session
  - [ ] P6.2e Query: recent sessions, session detail, score history per source file
- [ ] **P6.3** `teach-me history` subcommand — lists recent sessions with scores
- [ ] **P6.4** Unit tests using an in-memory SQLite DB (`:memory:`)

---

## Phase 7 — Terminal TUI

> Goal: Full interactive experience in the terminal using Bubbletea.

- [ ] **P7.1** Add `github.com/charmbracelet/bubbletea`, `lipgloss`, `bubbles` dependencies
- [ ] **P7.2** Global TUI shell (`internal/tui/model.go`)
  - [ ] P7.2a Top-level model with a view stack (push/pop screens)
  - [ ] P7.2b Keyboard navigation: arrow keys, enter, esc, `q` to quit
  - [ ] P7.2c Status bar: current mode, source file, LLM provider, elapsed time
- [ ] **P7.3** Screens
  - [ ] P7.3a **Home** — menu: Start Session, History, Config, Quit
  - [ ] P7.3b **Source picker** — file/directory browser
  - [ ] P7.3c **Mode picker** — select learning mode + configure session
  - [ ] P7.3d **Question view** — render question, await input, show evaluation with explanation
  - [ ] P7.3e **Exam timer overlay** — countdown displayed in status bar; auto-submit on zero
  - [ ] P7.3f **Socratic chat view** — scrollable message history, input field, streaming assistant turns
  - [ ] P7.3g **Results / summary screen** — final score, per-question breakdown, "Study again" prompt
  - [ ] P7.3h **History browser** — paginated list of past sessions
- [ ] **P7.4** Streaming integration: Bubbletea `tea.Cmd` wrapping the `Stream` interface, incremental re-renders
- [ ] **P7.5** Lipgloss styling: define a coherent theme (colours, borders, padding) in `internal/tui/theme.go`
- [ ] **P7.6** `teach-me tui` subcommand (also default when no subcommand given)

---

## Phase 8 — HTTP Server + Embedded Web UI

> Goal: `teach-me serve` opens a browser with a feature-identical web UI backed by the same core engine.

- [ ] **P8.1** `internal/server` package
  - [ ] P8.1a HTTP router (stdlib `net/http` + `gorilla/mux` or `chi`)
  - [ ] P8.1b Serve embedded `web/dist` assets via `embed.FS`; fallback to `index.html` for SPA routing
  - [ ] P8.1c Graceful shutdown on `SIGINT`/`SIGTERM`
- [ ] **P8.2** JSON API routes (all under `/api/v1/`)
  - [ ] P8.2a `POST /sessions` — create session (body: mode, source path, config)
  - [ ] P8.2b `GET /sessions` — list recent sessions
  - [ ] P8.2c `GET /sessions/:id` — session detail
  - [ ] P8.2d `POST /sessions/:id/questions` — generate next question (returns SSE stream)
  - [ ] P8.2e `POST /sessions/:id/answers` — submit answer, returns evaluation
  - [ ] P8.2f `POST /sessions/:id/socratic` — send Socratic turn (returns SSE stream)
  - [ ] P8.2g `GET /config` — return current non-sensitive config
  - [ ] P8.2h `PUT /config` — update config fields
- [ ] **P8.3** SSE streaming handler: flush chunks as `data:` events; close on stream end
- [ ] **P8.4** Web frontend (`web/src/`)
  - [ ] P8.4a Typed API client (`api/client.ts`) matching all routes above
  - [ ] P8.4b SSE hook (`hooks/useStream.ts`)
  - [ ] P8.4c Pages: Home, Session Setup, Quiz, Socratic Chat, Results, History, Config
  - [ ] P8.4d Shared components: QuestionCard, AnswerInput, ScoreBadge, StreamingText, Timer
  - [ ] P8.4e Basic responsive styling (Tailwind CSS or CSS Modules — pick one and document in `agents.md`)
- [ ] **P8.5** `teach-me serve [--port 7337] [--open]` subcommand
- [ ] **P8.6** `make web-build` script: `npm ci && npm run build` inside `web/`, output to `web/dist/` (picked up by `go generate`/`embed`)

---

## Phase 9 — Polish and Release Prep

- [ ] **P9.1** End-to-end test: spin up server, run a full MCQ session via HTTP, assert results
- [ ] **P9.2** `teach-me version` subcommand — print version, Go version, commit SHA (injected at build time via `-ldflags`)
- [ ] **P9.3** Review and tighten all error messages (user-facing, not stack traces)
- [ ] **P9.4** `scripts/release.sh` — cross-compile for `linux/amd64`, `darwin/arm64`, `darwin/amd64`, `windows/amd64`; produce archives
- [ ] **P9.5** Complete `README.md` with screenshots / demo GIF
- [ ] **P9.6** Write `CONTRIBUTING.md` with full dev setup walkthrough
- [ ] **P9.7** Final Docker image size audit; ensure runtime image is under 50 MB
- [ ] **P9.8** Add `CHANGELOG.md` stub for v0.1.0

---

## Backlog (post-v1)

> Not in scope for v1. Capture here to avoid scope creep during implementation.

- LAN multiplayer / competitive quiz sessions
- Spaced repetition algorithm (SM-2 / FSRS) for flashcard mode
- Additional input formats: PDF, DOCX, web URL, YouTube transcript
- Ollama support for local LLM + local embeddings
- Vector embeddings + semantic chunk retrieval (upgrade from chunk-and-send)
- Notion / Obsidian / Google Drive sync
- Mobile-friendly web UI
- Plugin system for custom question types
- Export session results to PDF / CSV
