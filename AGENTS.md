# AGENTS.md

## Workflow: крупные изменения через git worktree

Нетривиальные рефакторинги и фичи делаются в отдельных worktree, не в master:

```bash
# создать worktree на ветке
git worktree add -b feature/xxx ../ethstat-xxx master

# работаем там
cd ../ethstat-xxx
# ... правки, коммиты ...

# после проверки — мёржим в master
git checkout master
git merge --no-ff feature/xxx
git worktree remove ../ethstat-xxx
```

Каждый логический блок изменений — свой worktree. Проверка (`go build`, `golangci-lint`) перед мёржем обязательна.

## Build

```bash
make build   # runs `go build`
make test    # runs `go test ./...`
```

No code generation. Migrations are embedded via `go:embed` at compile time.

## Lint

```bash
golangci-lint run
```

Config is in `.golangci.yml`. There is no Makefile target for lint.

## Testing

**All tests are integration tests** — they require:
- A running **Postgres** on `127.0.0.1:5432` (user/pass: `postgres/postgres`, db: `ethstat`)
- A live **Infura** WebSocket endpoint (hardcoded in test files)

Run the full suite only when those are available. Apply migrations first with `go run . migrate up`.

## Entrypoints

| Command | Description |
|---|---|
| `go run . server` | Start HTTP server on `:9000` |
| `go run . migrate up` | Apply SQL migrations via tern |
| `go run . migrate down` | Roll back SQL migrations via tern |

- The `server` command is a **stub** — it returns `"Hello, World!"` and does not wire up the ETH stat service. The real pipeline lives in `internal/service/` and is exercised only by the integration test.
- Migrations use `tern` library (pgx-native) and are embedded via `//go:embed`.

## Config

Viper loads `$HOME/.ethstat.yaml` first, then binds env vars. The effective config is:

```yaml
pg:
  host: 127.0.0.1
  port: 5432
  user: postgres
  password: postgres
  name: ethstat
  ssl: disable
  pool_size: 100
```

Environment variable equivalents: `PG_HOST`, `PG_PORT`, `PG_USER`, etc.

## Architecture

Single-module repo (`github.com/rustwizard/ethstat`, Go 1.26).

| Package | Role |
|---|---|
| `cmd/` | Cobra CLI commands (server, migrate) |
| `internal/pg/` | Postgres connection pool helper |
| `internal/eth/` | Ethereum RPC client — fetch and parse blocks |
| `internal/repository/` | Postgres layer (pgx) — insert blocks and transactions |
| `internal/service/` | Orchestrates fetch → parse → save pipeline |

Tests live in `*_test/` subdirectories (e.g. `internal/eth/eth_test/`) using `package *_test` naming.

## Docker

```bash
./build-push-start.sh   # build images, push, then docker-compose up
```

Two images: `rustwizard/ethstat-server` and `rustwizard/postgres:13`. The entrypoint runs `migrate up` before starting the server.

**Port mismatch:** docker-compose maps `8080:8080`, but the server listens on `:9000`. If you fix `cmd/server.go`, update the compose file to match.
