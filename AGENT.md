# AGENT.md

## Project

**goble** is a lightweight, cross-platform desktop database management tool written in Go. It combines the clean UX of TablePlus with Prisma Studio-style foreign key navigation and one-paste connection strings, shipped as a single binary with no external runtime. Full details: `docs/PROJECT_OVERVIEW.md`.

## Why it exists

- **DBeaver** is powerful but runs on Java, which conflicts with other projects' JVM versions, and its UI is cluttered.
- **TablePlus** is clean but has no FK navigation and no connection string support.

Goble targets three problems: no runtime dependency, fast relational browsing (following foreign keys without leaving the grid), and fast connection setup (paste a URL).

## Learning goal

This is a personal project to learn Go in depth. Favor idiomatic Go and clear design over shortcuts. When introducing a Go concept for the first time (goroutines, channels, interfaces, error handling, context, package layout), briefly explain it.

## Rules

- **Comments:** default to none. Add one (in English) only when the code would otherwise mislead, such as a library quirk. Never narrate or restate code, write tutorial-style explanations, section dividers, TODOs or doc comments on self-explanatory identifiers. Explanations go in chat, not in code.

## Scope

**MVP:**
1. Connect to PostgreSQL, MySQL, SQLite via connection string or form; passwords in the OS keychain.
2. Schema/table sidebar; data grid with pagination, filtering, sorting.
3. Foreign key navigation: open the referenced row in a side panel and keep following. Back-references and hover preview are deferred.
4. Inline cell editing saved in one transaction; "Xem SQL" opens the pending SQL in the Query screen.
5. SQL editor with schema-aware autocomplete and saved queries.

**Later:** SSH tunnel, SQL Server, MongoDB, Redis, ERD from schema, schema diff.

## Architecture

- **Frontend**: Svelte 5 + TypeScript in the OS webview. Renders UI only.
- **Go core**: all DB access, connection string parsing, schema and FK lookups, queries.
- **Adapters**: PostgreSQL, MySQL, SQLite, and OS keychain, with every database behind the common `db.Conn` interface.
- Frontend talks to Go through Wails bindings.
- A referenced row is looked up only when its FK cell is clicked, so a page never causes N+1 queries.

## Tech stack

| Layer | Choice |
| --- | --- |
| Desktop shell | Wails v3 |
| Frontend | Svelte 5 + TypeScript |
| Data grid | Hand-written `<table>`, paged on the server |
| SQL editor | CodeMirror 6 |
| PostgreSQL | `jackc/pgx` v5 |
| MySQL / MariaDB | `go-sql-driver/mysql` |
| SQLite | `modernc.org/sqlite` (pure Go, no CGO) |
| Secrets | `zalando/go-keyring` |
| Testing | `testcontainers-go` |
| Build & release | Wails CLI (GitHub Actions planned) |
