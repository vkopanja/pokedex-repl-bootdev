# AGENTS.md

## Build & Run

```
make build   # outputs to bin/pokedex
./bin/pokedex  # starts REPL; type `help` for commands
```

Go 1.25.1, single module (`github.com/vkopanja/pokedex-repl-bootdev`), one dependency: `github.com/chzyer/readline`.

## Testing

Tests live in **`testing/`** (not co-located with source files):

```
go test ./testing/...
```

`pokecache/cache_test.go` exists in `internal/pokecache/` (co-located). The cache test sleeps 4 seconds to verify TTL reaping — factor this into any timing-sensitive changes.

## Architecture (one file, three internal packages)

- **`main.go`** — single entrypoint (~235 lines). All CLI commands defined inline as `cliCommand` structs with callbacks.
- **`internal/pokeapi/`** — HTTP calls to PokeAPI (`pokeapi.co`). Caches raw JSON in `pokecache`. Two base URLs: `/pokemon/{name}` and `/location-area/{name}`.
- **`internal/pokecache/`** — in-memory LRU-style cache with configurable TTL and a **background reaper goroutine**. Thread-safe via `sync.Mutex`.
- **`internal/utils/`** — `CleanInput()` (unused by main.go; only used by `testing/repl_test.go`).

## Gotchas

- **PokeAPI is the only data source** — no local fixtures, no mocking. Network-dependent by design.
- **Cache reaper runs forever** — `NewCache()` starts a goroutine that never stops. Don't call it in tests without controlling the interval.
- **History file** is written to `/tmp/.pokedex_history`. Not part of the binary.
- **No CI, no linting, no typecheck config.** Just `go build` and `go test`.
