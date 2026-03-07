# Teach Me

A single-user, local-first learning tool for the terminal and browser. Point it at your Markdown notes, choose a learning mode, and let an LLM turn your material into quizzes, flashcards, or a Socratic dialogue — all without your data leaving your machine.

---

## Features

| Mode | Description |
|---|---|
| **MCQ** | Multiple-choice questions generated from your notes |
| **Fill-in-the-blank** | Cloze-deletion questions |
| **Short Answer** | Open-ended questions graded by the LLM |
| **True / False** | Quick binary questions |
| **Exam** | Timed session over any combination of the above modes |
| **Socratic** | LLM-driven dialogue that guides you to answers through questions |

- Pluggable LLM backend — bring your own OpenAI or Anthropic API key
- Streaming responses for a fast, interactive feel
- Full-featured terminal TUI (Bubbletea) and a locally-served web UI (`teach-me serve`)
- All state (sessions, scores, history) stored locally in SQLite — no cloud, no accounts
- Single self-contained binary with the web UI embedded

---

## Architecture

```bash
┌─────────────────────────────────────────────────────────────┐
│                        teach-me binary                      │
│                                                             │
│   ┌──────────┐    ┌──────────────────────────────────────┐  │
│   │   CLI /  │    │              Core Engine             │  │
│   │   TUI    │───▶│  Chunker → Pipeline → LLM Provider   │  │
│   │ Bubbletea│    │       ↕              ↕               │  │
│   └──────────┘    │   Quiz Engine    Socratic Engine     │  │
│                   │       ↕                              │  │
│   ┌──────────┐    │   SQLite Storage                     │  │
│   │  HTTP    │───▶│                                      │  │
│   │  Server  │    └──────────────────────────────────────┘  │
│   │(embedded │                                              │
│   │ web UI)  │                                              │
│   └──────────┘                                              │
└─────────────────────────────────────────────────────────────┘
```

**Data flow for a session:**

1. User points the tool at a Markdown file or directory
2. Chunker splits content into context-sized passages
3. User selects a learning mode and configures a session
4. Pipeline assembles a system prompt + relevant chunks + user instruction
5. LLM provider streams the response (questions / dialogue turns)
6. Results are parsed, presented via TUI or web UI, and persisted to SQLite

---

## Tech Stack

| Layer | Technology | Reason |
|---|---|---|
| Backend / CLI | Go | Single binary, fast startup, easy cross-compile |
| TUI | [Bubbletea](https://github.com/charmbracelet/bubbletea) | Elm-architecture TUI, same executable |
| Web frontend | React + TypeScript + Vite | Type safety, fast dev iteration |
| Frontend delivery | `embed.FS` in Go | One binary, `teach-me serve` just works |
| Persistence | SQLite (`modernc.org/sqlite`) | Zero-dependency, file-based, single-user |
| Config | TOML (`~/.teachme/config.toml`) | Human-readable, easy to hand-edit |
| LLM | OpenAI / Anthropic (pluggable) | Both have streaming APIs; interface is swappable |
| Containerization | Docker + Docker Compose | Dev parity + distribution |

---

## Project Structure

```bash
teach-me/
├── .air.toml                  # Air hot-reload config (watches *.go → tmp/teach-me)
├── cmd/
│   └── teachme/
│       └── main.go            # Entry point; wires up CLI commands
├── internal/
│   ├── config/                # Load/save ~/.teachme/config.toml
│   ├── llm/                   # LLM abstraction layer
│   │   ├── provider.go        # Provider interface + streaming types
│   │   ├── openai/            # OpenAI implementation
│   │   └── anthropic/         # Anthropic implementation
│   ├── chunker/               # Markdown parsing and context chunking
│   ├── pipeline/              # Prompt assembly (system prompt + chunks + instruction)
│   ├── quiz/                  # Question generation and session logic
│   │   ├── types.go           # Shared question/answer types
│   │   ├── generator.go       # Calls pipeline → LLM → parses output
│   │   └── modes/             # mcq, fitb, shortanswer, truefalse, exam
│   ├── socratic/              # Socratic dialogue engine
│   ├── storage/               # SQLite: sessions, scores, history
│   ├── tui/                   # Bubbletea models, views, components
│   └── server/                # HTTP server; serves embedded web assets + JSON API
├── web/                       # React + TypeScript frontend
│   ├── src/
│   │   ├── components/
│   │   ├── pages/
│   │   ├── hooks/
│   │   └── api/               # Typed fetch client matching server routes
│   └── vite.config.ts
├── scripts/                   # build-web.sh, release.sh
├── docker/
│   ├── Dockerfile
│   └── docker-compose.yml
├── Makefile
├── go.mod
├── README.md
├── TASKS.md
└── agents.md
```

---

## Quick Start

### Binary

```bash
# Install
go install github.com/arihant-dev/teach-me/cmd/teachme@latest

# Configure your LLM key
teach-me config set llm.provider openai
teach-me config set llm.api_key sk-...

# Run a quiz session
teach-me quiz --file ./notes.md --mode mcq

# Or launch the web UI
teach-me serve          # opens http://localhost:7337
```

### Docker

```bash
# Dev container — no local Go or Node needed
make docker-dev

# Production container
make docker-app

# Pass a notes directory to the production container
NOTES_DIR=~/notes make docker-app
```

---

## Configuration

Config lives at `~/.teachme/config.toml`.

```toml
[llm]
provider = "openai"         # "openai" | "anthropic"
api_key  = "sk-..."
model    = "gpt-4o"         # or "claude-3-5-sonnet-20241022"
stream   = true

[session]
chunk_size   = 1500         # tokens per chunk (approximate)
chunk_overlap = 150

[server]
port = 7337
```

---

## Development

```bash
# Install Go deps
go mod download

# Build web frontend
make web-build              # runs npm ci + vite build inside web/

# Build full binary (embeds web assets)
make build

# Run in dev mode (hot reload: air for Go, Vite for web)
make dev                    # requires air: go install github.com/air-verse/air@latest

# Run tests and checks
make test
make vet
make lint

# Docker (no local Go or Node needed)
make docker-dev             # dev container with hot reload
make docker-app             # production container
```

---

## Contributing

See `agents.md` for the authoritative technical context used by both human contributors and AI coding agents. All architectural decisions and their rationale are recorded in the decision log at the bottom of that file.

- Branch from `main`, PR back to `main`
- Each PR must include a `TASKS.md` update if any task status changes
- If you make an architectural decision, add an entry to the decision log in `agents.md`
- Keep the Go module path consistent: `github.com/arihant-dev/teach-me`

---

By [Arihant Jain](https://arihant-jain.me)

---

## License

MIT
