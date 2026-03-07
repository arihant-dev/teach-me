# Contributing to Teach Me

Thanks for your interest. Before you start, read `agents.md` — it is the authoritative technical reference for this project and contains the interface contracts, conventions, and a decision log.

---

## Prerequisites

| Tool | Version |
|---|---|
| Go | ≥ 1.22 |
| Node | ≥ 20 |
| npm | ≥ 10 |
| golangci-lint | latest |
| air (optional, for `make dev`) | latest |

Or use Docker (no local Go/Node needed):

```bash
docker compose up dev
```

---

## Development workflow

```bash
# Install Go and Node deps
go mod download
cd web && npm ci && cd ..

# Build web assets (required before go build)
make web-build

# Build the binary
make build

# Run tests and linter
make test
make lint

# Hot-reload dev mode (requires air + node)
make dev
```

---

## Pull request checklist

- [ ] `make test` passes
- [ ] `make vet` produces no output
- [ ] `TASKS.md` is updated (mark finished tasks `[x]`, add new ones if discovered)
- [ ] If you made an architectural decision, add an entry to the decision log in `agents.md`
- [ ] No new top-level packages outside `cmd/` and `internal/` without prior discussion

---

## Conventions

Full details are in `agents.md §5`. Key points:

- Return errors; never `panic` in library code.
- Every function that touches the LLM or SQLite takes `context.Context` as its first argument.
- No package-level singletons or global state.
- Table-driven tests in `*_test.go` files alongside the package under test.
- Web API calls go through `web/src/api/client.ts` — no inline `fetch` in components.
