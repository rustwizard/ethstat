# ethstat

Statistics server for the Ethereum network. Parses Ethereum blocks and saves transaction data to Postgres.

## Prerequisites

- Go 1.26+
- Postgres (default: `postgres://postgres:postgres@127.0.0.1:5432/ethstat`)

## Quick start

```bash
# apply migrations
go run . migrate up

# start server
go run . server
```

## Commands

| Command | Description |
|---|---|
| `go run . server` | Start HTTP server on `:9000` |
| `go run . migrate up` | Apply SQL migrations |
| `go run . migrate down` | Roll back SQL migrations |

## Config

Create `$HOME/.ethstat.yaml`:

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

Or use environment variables: `PG_HOST`, `PG_PORT`, `PG_USER`, `PG_PASSWORD`, `PG_NAME`, `PG_SSL`, `PG_POOL_SIZE`.

## Build & test

```bash
make build    # go build
make test     # go test ./...
```

## Lint

```bash
golangci-lint run
```

## Docker

```bash
docker compose up
```

## License

The original source code is licensed under the [MIT + NO CLAUDE License (MITNC-1.0)](LICENSE). This is a source-available license, not OSI-approved open source.

Third-party dependencies and files retain their respective licenses.
