# Progress

## Status
**Phase 5 done** (2026-11-24): ClickHouse, Neo4j, Memcached and DynamoDB, UI first. Released as `v0.2.0` (draft). Next: Phase 6 polish (more themes, website).

## Done
- 2026-12-03 v0.2.1: key-file fallback. When the OS keychain is unavailable (Secret Service missing on WSL, servers, CI), `internal/secrets` keeps the state key, connection passwords and the password hash in `karotx.keys` (0600, JSON) next to the workspace; the keychain is still tried first, and a key in the file is found later even when a keychain appears. Checked in WSL without D-Bus (starts, reopens the workspace). Unit tests in `secrets_test.go`.
- 2026-11-22 Services-file integration (contract: docs/services-file.md), generic since KarotX is public; LampRabit is the first user:
  - `--services <file>` (alias `--lamprabit`) polls the services file every second; databases show as managed connections in a sidebar group named after the file's `source` (default "Services"). They live in memory only (never in the .kxs or keychain), can't be edited or deleted, and unsupported types (ClickHouse, Neo4j, Memcached) or stopped ones are shown greyed with the reason.
  - The UI listens on `GET /api/connections/events` (server-sent events) and reloads the list on every change; tabs of removed databases close; a broken file keeps the last good list and shows a warning toast.
  - Verified: Go tests (parsing, add/remove/broken-file reload), live binary run (file created after start, picked up, SSE pushed). Not yet clicked through in a browser.
- Requirements gathered (see context.md, decisions.md).
- Phase 0: CLI flags, encrypted state file (key in OS keychain), optional password auth (session cookie, 30 days), embedded React UI, theme token system with `karot` theme (light/dark/system), app shell (sidebar, welcome screen, login).
  - Verified: state survives restart, wrong-password rejection, SPA fallback, screenshots in both modes.
- Phase 0.5 (owner feedback): `.kxs` extension; password moved from CLI to Settings → Security (keychain, local-only); full UI redesign.
  - Redesign: home with database tiles, status bar with live activity, settings dialog (Appearance / Security / About), lock screen, boot screen, toasts.
  - Verified end-to-end with Playwright on Edge: set password → lock → wrong password → unlock → remove password. Screenshots in light and dark.
  - "New connection" and the database tiles currently show a "coming next" toast. Phase 1 replaces it with the wizard.

- Phase 1: relational core.
  - Backend: `model`, `driver` (interface, SQL splitter and classifier), `driver/sqldb` (one database/sql core plus postgres/mysql/sqlite dialects), `conn` (manager: sessions, secrets, cancellable queries), `tunnel` (SSH with password/key/agent, jump hosts, host-key pinning).
  - API: connection CRUD/test/connect, tree, query, browse, apply (with dry-run), cancel, workspace tabs.
  - UI: connection wizard (URL paste, TLS, SSH hops, production/read-only), sidebar tree, tabs (restored on reload), table grid (virtualized, sort, filter, paging, inline edit / insert / delete, then review SQL, then a transactional save), SQL editor (CodeMirror, schema autocomplete, multi-statement results, stop).
  - Brand: the owner's logo (web/public/KarotX-logo.svg) drives the mark, the wordmark and the `karot` theme colours.
  - Verified:
    - Go tests (splitter, SQLite end-to-end).
    - A Playwright UI walkthrough on SQLite.
    - API end-to-end on LampRabit's Postgres 18 and MariaDB 12: types, edits, cancel, production guard, read-only.
  - Live verification gaps were closed on 2026-11-21 (see below).

- 2026-11-18 UX round (owner feedback):
  - SQLite file browser.
  - "+" opens a database tab with table cards and a growing query box.
  - Custom context menus (tree, cards, grid cells, tabs, connections).
  - The new-connection button is now an icon next to the logo.
  - Redesigned tabs and a WHERE filter bar.
  - Data/Structure views for tables.
  - Table designer (create/alter), create/drop database or schema, empty/drop table with typed confirmation.
  - Command palette and keyboard shortcuts.
  - Verified: a Playwright walkthrough (SQLite), plus DDL, tables/columns and scope-isolation checks on Postgres 18 and MariaDB 12.

- 2026-11-18 follow-ups:
  - Primary-key changes (Postgres/MySQL/MariaDB), SQLite table rebuilds, and creating new SQLite files.
  - A query box in table tabs, a single-row table toolbar, a designer without horizontal scroll, and no empty context menus.
  - Verified:
    - Go tests (rebuild with trigger, new file).
    - Playwright at 1065×648 (no horizontal scroll; rebuild kept rows; NULL filled with default).
    - Primary-key moves on Postgres 18 and MariaDB 12 using the real ddl.ts.

- Release pipeline: CI (UI build, gofmt, vet, race tests, cross-platform GoReleaser dry run) is green on GitHub. A `v*` tag runs tests and builds Windows, macOS and Linux archives for amd64 and arm64 into a draft GitHub Release for manual publication.
- 2026-11-21: Tagged the feature-complete Phase 0–4 MVP as `v0.1.0`. The tag and release notes were pushed; GitHub Actions was triggered to build the six platform archives and checksums. The release remains a draft for the owner to review and publish.

- 2026-11-21 Phase 1 completion:
  - Guiding principle recorded: **UI first, query second** (context.md, README rule 0).
  - SSH tunnels are verified with in-process SSH servers (`internal/tunnel/sshtest`):
    - Password, key, key with passphrase, and agent logins.
    - Two-hop jump hosts.
    - Host-key trust on first contact, changed-key warning, and known_hosts.
    - Live: Postgres 18, MariaDB 12 and MySQL 26 through a two-hop tunnel.
  - TLS:
    - Unit tests with a generated CA run real handshakes for verify, host-name mismatch, unknown CA, require, and client certificates.
    - Live: MariaDB and MySQL connect encrypted, and verify refuses their self-signed certificates.
    - The local Postgres has TLS off, so its live TLS case is skipped; the pgx TLS options are unit-tested.
  - Oracle MySQL 26 passes the full API suites (queries, edits, production guard, read-only, designer DDL, scope isolation, primary-key moves).
  - Postgres database switcher:
    - The tree lists the server's databases; each database gets its own session.
    - The database tab shows a Database / Schema picker.
    - Create and drop database or schema from the UI.
  - Expanded sidebar folders are saved in the workspace and restored (they reconnect and load on start).
  - Live tests run with `KAROTX_IT_PG` / `KAROTX_IT_MYSQL` (see README → Develop).

- Phase 2: Query Commander (UI first).
  - Backend: `ForeignKeys(schema)` for Postgres, MySQL/MariaDB and SQLite, served at `GET /api/connections/{id}/foreignkeys`.
  - `web/src/lib/commander.ts` is the model and SQL generator: filters → WHERE, joins, columns, group by + metrics, sort, limit, and FK join suggestions. It is unit-tested in `web/test` (`pnpm -C web test`, run in CI).
  - Query tabs open in **Builder** mode. The steps are Data → Join (FK suggestions) → Columns → Filter → Summarize → Sort & limit. Live SQL appears beside the steps, with Copy, Edit as SQL and Run. The builder state is saved with the tab.
  - Table tabs use the visual filter chips (`FilterBar`). A SQL toggle switches to raw WHERE. Grid "Filter by value" adds a chip. Ctrl+F opens the filter from anywhere.
  - "Build a query" entry points: the database view header, table cards, the table menu and the tree's right-click menu.
  - Verified:
    - Unit tests (generator, SQLite FKs including composite keys).
    - A Playwright walkthrough on SQLite: the builder's result equals hand-written SQL, and the chip filter works.
    - Live FK discovery and builder SQL on Postgres 18, MariaDB 12 and MySQL 26.

- Phase 3 + 4: Redis and MongoDB (UI first).
  - Driver capability interfaces (`SQL`, `KeyValue`, `Document`) replace the single SQL-shaped `Conn`.
  - Redis: db switcher with key counts, pattern search, type filter, type-aware editors (string with JSON formatting, hash, list, set, zset, stream), rename, TTL popover with live countdown, new-key dialog, redis-cli style console with history. Upstash preset; `redis://`/`rediss://` URLs.
  - MongoDB: database/collection tree, collection tab with table and JSON views, filter chips built from sampled fields (raw JSON filter as fallback), document edit/insert/delete, aggregation and command console, create/drop collection and database. SRV and seed lists, auth source, Atlas preset; `mongodb(+srv)://` URLs.
  - SSH tunnel channels are bridged through `net.Pipe` so drivers that set deadlines (Mongo) work through tunnels.
  - Verified:
    - miniredis unit tests (browse, edit, write classification, command splitting); live MongoDB 9 tests directly and through SSH (`KAROTX_IT_MONGO`).
    - Playwright walkthroughs of both in Edge, light and dark: hash/string/TTL/new key/console on Redis; filter, JSON view, edit, aggregation and drop database on MongoDB.

- Import / export (v0.2 scope, UI first):
  - Export dialog from table menus, tree menus, the database/collection/Redis tabs and every query result footer. Formats: CSV (separator, header, NULL text), JSON, JSON Lines, SQL INSERTs; database dumps (structure, data, optional DROP, table picker, FK order); MongoDB database → zip; Redis keys → JSON with full values, TTL and base64 for binary.
  - Exports stream from the server; on Chrome/Edge they stream straight into the file picked with the save dialog, elsewhere they download. Query exports re-run the statement in a read-only session, so every row is exported.
  - Import dialog: drop or pick CSV/TSV/JSON/JSON Lines → preview → map columns (auto-matched; new tables get inferred types) → batched run with progress, rate and Stop. Options: empty cells as NULL, detect numbers (documents), empty the target first (same transaction as the first batch, production-guarded).
  - .sql files run statement by statement with live progress and per-statement errors (stop or continue). Redis exports restore with skip/replace. "Copy from another connection" reads any SQL table or Mongo collection page by page.
  - Verified: Go unit tests (SQLite transfer, literals, row writers, FK order, Redis dump/restore); frontend unit tests (CSV parser, inference, mapping, conversion); Playwright walkthrough in Edge of every SQLite and Redis flow, light and dark. MongoDB and Postgres/MySQL exports were not run live (LampRabit's database runtimes are not installed right now).

- 2026-11-24 Phase 5: ClickHouse, Neo4j, Memcached, DynamoDB (design in decisions.md).
  - ClickHouse: `sqldb` dialect; designer creates MergeTree tables; grid read-only. Presets: ClickHouse, ClickHouse Cloud.
  - Memcached: `memcachedrv` (own text/meta protocol client) behind the Redis key browser. Key listing uses `lru_crawler metadump`, which memcached documents as best effort: once in a walkthrough a just-viewed key was missing from one search (not reproducible in 12 retries).
  - DynamoDB: `dynamodrv` behind the collection tab; filters → Query/Scan expressions; PartiQL console; new-table dialog with keys.
  - Neo4j: `Graph` capability, `neo4jdrv`, graph tab (SVG force layout, `lib/cypher.ts`). Presets: Neo4j, Neo4j Aura. URL paste for neo4j://, bolt://, clickhouse://.
  - Services file now enables all four types; unknown types show "Unavailable".
  - Fixed: RedisTab selector returned a fresh `[]` before the tree loaded, which looped React until the page went blank (pre-existing; Memcached made it reliable).
  - Verified: Go unit tests (fake memcached, filter translation, value round trip, Cypher write classification); live tests against Memcached 1.6.45, DynamoDB Local 3.3 and Neo4j 2026.10 (incl. the tunnel forwarder); frontend tests (`cypher.test.mjs`); a Playwright walkthrough in Edge (light and dark) of all three through `--services`.
  - Not verified live: ClickHouse (no Windows server build available here); Neo4j/DynamoDB over TLS and real AWS.
- 2026-11-24: Tagged `v0.2.0`; GitHub Actions built the six archives and checksums into a draft release for the owner to review and publish.

## Next
- Phase 6: more themes, website.
- Possible Commander follow-ups: self-joins (table aliases), date-part grouping (by day/month), and value pickers that suggest distinct values.

## Open questions
None right now.
