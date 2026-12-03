# KarotX

A fast, friendly database client that ships as a single binary. Start it from the terminal and use it in your browser.

Supports PostgreSQL (and Supabase, Neon, CockroachDB), MySQL / MariaDB (and PlanetScale, TiDB), SQLite, ClickHouse, Redis, Memcached, MongoDB, DynamoDB and Neo4j.
Part of the [LampRabit](https://github.com/LampRabit) family.

> Early development. See [.ai/roadmap.md](.ai/roadmap.md) for what's planned.

## Run

```sh
karotx                      # http://localhost:8732, workspace in ./karotx.kxs
karotx --port 9000 --state ~/work.kxs --theme karot
```

| Flag | Default | Description |
|------|---------|-------------|
| `--host` | `0.0.0.0` | Address to listen on |
| `--port` | `8732` | Port to listen on |
| `--state` | `karotx.kxs` | Encrypted workspace file (connections, open tabs) |
| `--theme` | from state file | UI theme id |
| `--no-open` | `false` | Don't open the browser on start |
| `--services` | — | Services file to watch: databases another tool (e.g. LampRabit) lists there appear live ([docs](docs/services-file.md)). `--lamprabit` is an alias |

The workspace file (`.kxs`) is encrypted with a key stored in your OS keychain. Database passwords are also kept in the keychain, never in the file. Where the OS has no keychain (Linux without Secret Service: WSL, servers, CI runners), KarotX keeps these keys in `karotx.keys` next to the workspace file, readable only by you (mode 0600), and says so when it starts.

**Password protection** is set once from **Settings → Security**. It's stored as an Argon2id hash in your OS keychain and applies to every workspace. For safety, it can only be set or changed from the computer running KarotX.

## Develop

Requires Go 1.26+, Node 22+ and pnpm.

```sh
pnpm -C web install
pnpm -C web build && go build -o karotx ./cmd/karotx   # full binary

# live UI development: run both
go run ./cmd/karotx --no-open
pnpm -C web dev                                        # http://localhost:5173, proxies /api
```

### Live tests

Unit tests run everywhere. Live tests against real servers are opt-in:

```sh
KAROTX_IT_PG=127.0.0.1:5432:postgres:postgres \
KAROTX_IT_MYSQL=127.0.0.1:3306:root,127.0.0.1:3307:root \
go test ./internal/driver/sqldb -run TestLive -v

KAROTX_IT_MONGO=127.0.0.1:27017 go test ./internal/driver/mongodrv -run TestLive -v
KAROTX_IT_MEMCACHED=127.0.0.1:11211 go test ./internal/driver/memcachedrv -v
KAROTX_IT_DYNAMO=http://127.0.0.1:8000 go test ./internal/driver/dynamodrv -v   # DynamoDB Local
KAROTX_IT_NEO4J=127.0.0.1:7687:password go test ./internal/driver/neo4jdrv -v
```

These connect through a real two-hop SSH tunnel (in-process SSH servers) and check TLS where the server offers it. Passwords, if needed, go in `KAROTX_IT_PG_PASSWORD` and `KAROTX_IT_MYSQL_PASSWORD`. Redis and Memcached tests use in-process fakes, so they always run.

## Release

CI (`.github/workflows/ci.yml`) runs on every push and pull request:
- Builds the UI.
- Runs `gofmt`, `go vet` and `go test -race`.
- Does a full **release dry run** that cross-compiles every platform without publishing.

To build a release draft, push a version tag:

```sh
git tag v0.1.0
git push origin v0.1.0
```

`.github/workflows/release.yml` then runs GoReleaser (`.goreleaser.yaml`). It builds single self-contained binaries for Windows, macOS and Linux (amd64 and arm64) with the UI embedded, and attaches them with `checksums.txt` to a **draft GitHub Release**. Review and publish the draft manually. Tags with a suffix such as `v0.2.0-rc1` are marked as pre-releases.
