# agents.md — Authoritative Context for AI Coding Agents

> This file is the single source of truth for architectural decisions, conventions, and data flow.
> **Update this file whenever you make a decision that affects architecture, interfaces, or project conventions.**
> Keep entries tight. Prefer bullet points over prose.

---

## 1. Project Snapshot

- **What**: Single-user, local-first learning tool. Generates quizzes and Socratic dialogues from the user's own Markdown notes using an LLM.
- **Who runs it**: One person, on their own machine. No cloud, no auth, no multi-tenancy.
- **Surfaces**: Terminal TUI (default) + locally-served web UI (`teach-me serve`).
- **Distribution**: Single Go binary with the web frontend embedded. Also available via Docker.

---

## 2. Repository Layout

```bash
cmd/teachme/main.go        Entry point. Wires Cobra commands → internal packages.
cmd/teachme/config.go      `teach-me config set/show` subcommands.
cmd/teachme/version.go     `teach-me version` — ldflags-injected build info.
cmd/teachme/{serve,quiz,llm}.go  Subcommand stubs; implemented in later phases.
internal/config/           Load/save TOML config at ~/.teachme/config.toml
internal/llm/              LLM abstraction. provider.go defines the interface.
internal/llm/openai/       OpenAI streaming implementation.
internal/llm/anthropic/    Anthropic streaming implementation.
internal/chunker/          Markdown → []Chunk. No external tokeniser.
internal/pipeline/         Assembles []llm.Message from chunks + mode + instruction.
internal/quiz/             Question types, generator (orchestrator), mode implementations.
internal/quiz/modes/       One file per mode: mcq, fitb, shortanswer, truefalse, exam.
internal/socratic/         Multi-turn Socratic dialogue engine.
internal/storage/          SQLite via modernc.org/sqlite (pure Go, no CGO).
internal/tui/              Bubbletea models and views.
internal/server/           HTTP server; serves embedded web/dist + JSON API.
web/                       React + TypeScript + Vite frontend.
web/src/api/client.ts      Typed fetch client. Must mirror server routes exactly.
web/src/hooks/useStream.ts SSE streaming hook.
docker/                    Dockerfile (multi-stage) + docker-compose.yml.
scripts/                   build-web.sh, release.sh.
.air.toml                  Air hot-reload config (watches *.go, rebuilds to tmp/teach-me).
Makefile                   Primary dev interface: build, test, vet, lint, web-build, dev,
                           docker-dev, docker-app, clean.
```

---

## 3. Key Interfaces

### 3.1 LLM Provider

```go
// internal/llm/provider.go

type Provider interface {
    Complete(ctx context.Context, req Request) (Stream, error)
    Name() string
}

type Request struct {
    Model       string
    Messages    []Message
    Temperature float32
    MaxTokens   int
}

type Message struct {
    Role    string // "system" | "user" | "assistant"
    Content string
}

type Stream interface {
    Next() (Chunk, error) // io.EOF signals end of stream
    Close() error
}

type Chunk struct {
    Delta        string
    FinishReason string // "stop" | "length" | "" (mid-stream)
}
```

- Instantiate via `llm.NewProvider(cfg)` factory — returns the correct implementation based on `config.llm.provider`.
- Never import a concrete provider package outside of the factory. All call sites use the `Provider` interface.

### 3.2 Chunker

```go
// internal/chunker/chunker.go

type Chunk struct {
    Text    string
    Source  string // file path
    Heading string // nearest parent heading, empty if none
}

func Chunk(path string, cfg ChunkConfig) ([]Chunk, error)
// path may be a file or directory; walks dirs for *.md files
```

### 3.3 Quiz Types

```go
// internal/quiz/types.go

type QuestionType string
const (
    MCQ         QuestionType = "mcq"
    FITB        QuestionType = "fitb"
    ShortAnswer QuestionType = "short_answer"
    TrueFalse   QuestionType = "true_false"
)

type Question interface {
    ID()     string
    Type()   QuestionType
    Prompt() string
}

type Evaluation struct {
    Correct     bool
    Score       float64 // 0.0–1.0
    Explanation string
}

type SessionConfig struct {
    Mode        QuestionType
    NumQuestions int
    TimeLimitSec int    // 0 = unlimited
    SourcePath   string
}
```

### 3.4 Pipeline

```go
// internal/pipeline/pipeline.go

type Pipeline struct {
    Provider llm.Provider
}

func (p *Pipeline) BuildMessages(mode quiz.QuestionType, chunks []chunker.Chunk, instruction string) []llm.Message
func (p *Pipeline) Run(ctx context.Context, mode quiz.QuestionType, chunks []chunker.Chunk, instruction string) (llm.Stream, error)
```

### 3.5 Storage

```go
// internal/storage/storage.go

type Store interface {
    CreateSession(cfg quiz.SessionConfig) (sessionID string, err error)
    SaveQuestion(sessionID string, q quiz.Question) error
    SaveAnswer(sessionID string, questionID string, raw string, eval quiz.Evaluation) error
    CloseSession(sessionID string, summary string) error
    ListSessions(limit int) ([]SessionSummary, error)
    GetSession(sessionID string) (SessionDetail, error)
}
```

---

## 4. Data Flow

### Standard quiz session

```bash
User input (file path + mode)
    │
    ▼
chunker.Chunk(path, cfg)              → []Chunk
    │
    ▼
pipeline.BuildMessages(mode, chunks)  → []llm.Message
    │
    ▼
provider.Complete(ctx, req)           → Stream
    │
    ▼
mode.Parse(stream)                    → []Question    (consumes full stream)
    │
    ├─▶ tui / web: render question to user
    │
    ▼
user submits Answer
    │
    ▼
mode.Evaluate(question, answer)       → Evaluation    (may call LLM for short answer)
    │
    ▼
storage.SaveAnswer(...)
    │
    ▼
repeat until NumQuestions exhausted or time limit hit
    │
    ▼
storage.CloseSession(...)
    │
    ▼
tui / web: render summary screen
```

### Socratic session

```bash
User submits message
    │
    ▼
socratic.Session.Turn(msg)
    │   appends to message history
    │   calls pipeline.Run with full history + system persona
    ▼
Stream → tui / web renders incrementally
    │
    ▼
on exit: socratic.Session.Summary() → calls LLM for a closing reflection
```

### Server (web UI) flow

```bash
React page → fetch /api/v1/sessions/:id/questions (POST)
    │
    ▼
server handler → quiz.Generator.Next(ctx, sessionID) → Stream
    │
    ▼
SSE handler writes `data: <chunk>\n\n` as they arrive
    │
    ▼
web/src/hooks/useStream.ts reconstructs and renders incrementally
```

---

## 5. Conventions

### Go

- **Error handling**: return errors; never `panic` in library code. Panic only in `main` for unrecoverable config issues.
- **Context**: every function that calls the LLM or SQLite must accept `context.Context` as the first argument.
- **No global state**: pass dependencies explicitly. No package-level singletons.
- **Naming**: exported types use full words (`ChunkConfig`, not `CfgChunker`). Private helpers use short names.
- **Tests**: table-driven tests preferred. Filename: `foo_test.go` in the same package. Use `t.Helper()` in test utilities.
- **Logging**: use `log/slog` (stdlib). No `fmt.Println` in library code. TUI and server have their own output paths.
- **Module path**: `github.com/arihant-dev/teach-me` — update this once the repo URL is confirmed; search-replace across `go.mod` and all imports.

### LLM output parsing

- Request **JSON output** from the LLM in all quiz modes. Include the JSON schema in the system prompt.
- Wrap the parse step in a retry: if JSON is malformed, send a correction message and try once more before returning an error.
- Never trust raw LLM output without validation against the expected schema.

### TypeScript / React

- All API calls go through `web/src/api/client.ts`. No inline `fetch` calls in components.
- Use `useStream` hook for all SSE connections; do not open `EventSource` directly in components.
- Co-locate component styles with the component file (CSS Modules: `MyComponent.module.css`).
- No default exports. Use named exports everywhere.

### Prompt templates

- Live in `internal/pipeline/templates/`. One file per mode (e.g., `mcq.go` with a `const SystemPromptMCQ = "..."` string).
- Templates must include explicit JSON schema in the system prompt and state the language (English unless configured otherwise).
- Do not interpolate user content directly into system prompts. Put user content in a `user` role message.

### Docker

- The `Dockerfile` is multi-stage: `node:20-alpine` builds web assets; `golang:1.22-alpine` builds the binary with `CGO_ENABLED=0`; `alpine:3.20` is the minimal runtime (ca-certificates + tzdata only).
- The `docker-compose.yml` `dev` service background the Vite dev server with `(cd /app/web && npm ci && npm run dev &)` then calls `/go/bin/air` in the foreground. Air binary is referenced by absolute path because `go install` adds it to `/go/bin`, which may not be on `$PATH` mid-script.
- Run Docker targets from the project root via `make docker-dev` / `make docker-app` — these pass `-f docker/docker-compose.yml` automatically. Do not `cd docker/` and run `docker compose` directly.

---

## 6. What NOT To Do

- **Do not** add a vector database or embedding API calls. v1 uses chunk-and-send exclusively. (Backlogged.)
- **Do not** add authentication, user accounts, or any remote storage. This is a single-user local tool.
- **Do not** add an SSH server. The TUI runs locally via `bubbletea`; it is not served over SSH.
- **Do not** use CGO anywhere. `modernc.org/sqlite` is chosen explicitly to avoid CGO.
- **Do not** import concrete LLM provider packages outside of `internal/llm/` factory function.
- **Do not** hardcode API keys, model names, or port numbers outside of the config package.
- **Do not** add a full tokeniser library just for chunk sizing. Word-count heuristic is sufficient for v1.
- **Do not** create new top-level packages outside of `cmd/` and `internal/` without discussing first.

---

## 7. Environment and Build

```bash
# Prerequisites
go >= 1.22
node >= 20
npm >= 10
air  (go install github.com/air-verse/air@latest)   # local dev only
golangci-lint                                        # local lint only

# Key build steps
make web-build    # npm ci + vite build → web/dist/ (must run before go build)
make build        # go build (embeds web/dist via embed.FS)
make test         # go test ./...
make vet          # go vet ./...
make lint         # golangci-lint run
make dev          # vite dev (background) + air hot-reload (foreground)

# Docker (no local Go/Node needed)
make docker-dev   # dev container: air + vite inside golang:1.22 image
make docker-app   # production container: build + serve

# Embed directive (in internal/server/assets.go)
//go:embed all:../../web/dist
var webAssets embed.FS
```

---

## 8. Decision Log

> Add a new entry for every decision that affects architecture, interfaces, conventions, or tooling.
> Format: `YYYY-MM-DD | Decision | Rationale`

| Date | Decision | Rationale |
|---|---|---|
| 2026-03-07 | Go for backend + CLI, TypeScript for web frontend | Go: single binary, fast startup, trivial cross-compile. TS: type safety in the browser layer, ecosystem fit. |
| 2026-03-07 | Bubbletea for TUI (local process, not SSH server) | Simpler deployment — no SSH daemon needed. Same Charm aesthetic without the network layer. |
| 2026-03-07 | Pluggable LLM provider interface from day one | Prevents lock-in. OpenAI + Anthropic for v1; Ollama and others are drop-in additions later. |
| 2026-03-07 | Chunk-and-send, no vector DB for v1 | Reduces infrastructure surface. A markdown file is small enough to fit key context in a prompt. Vector search is backlogged. |
| 2026-03-07 | `modernc.org/sqlite` (pure Go) instead of `mattn/go-sqlite3` | Eliminates CGO requirement, simplifying cross-compilation and Docker builds. |
| 2026-03-07 | Web assets embedded in Go binary via `embed.FS` | `teach-me serve` works with zero external files. One binary for distribution. |
| 2026-03-07 | Docker for both dev (contributor parity) and distribution (end-user convenience) | Contributors need no Go/Node installed locally. End users get a one-liner install path. |
| 2026-03-07 | SQLite for all local persistence | Single-user, local-first — no backend DB needed. SQLite is reliable, embeds cleanly, and survives process restarts. |
| 2026-03-07 | JSON output format requested from LLM in all quiz modes | Structured output is parseable deterministically. Markdown enumeration is fragile. |
| 2026-03-07 | CSS Modules for web component styling (not Tailwind) | Zero runtime, scoped by default, no class-name purge step needed, works cleanly with Vite. |
| 2026-03-07 | Call air via `/go/bin/air` (absolute path) in docker dev service | `go install` adds binaries to `/go/bin`; mid-script `$PATH` may not include it. Absolute path is unambiguous and avoids shell reload. |
| 2026-03-07 | Docker targets via `make docker-dev` / `make docker-app` (not raw `docker compose`) | `docker-compose.yml` lives in `docker/` (not root); Makefile targets pass `-f docker/docker-compose.yml` automatically so callers never need to remember the path. |
