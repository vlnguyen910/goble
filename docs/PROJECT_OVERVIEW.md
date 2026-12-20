# Project Overview

A lightweight, cross-platform desktop database management tool written in Go. It aims to combine the clean, minimal UX of TablePlus with Prisma Studio–style foreign key navigation and one-paste connection strings, shipped as a single binary with no external runtime.

## Problems

| Tool | Strength | Pain points |
| --- | --- | --- |
| DBeaver | Supports many databases and features | Built on Java, so it often conflicts with the Java version required by other projects; cluttered, hard-to-use UI |
| TablePlus | Clean, minimal, easy to use | No foreign key navigation (you must open another table to see what an ID refers to); no connection string support, every parameter must be entered by hand |

In short:

1. **Runtime dependency**: the tool should not drag in a runtime (like the JVM) that clashes with the dev environment.
2. **Slow relational browsing**: no quick way to see the record a foreign key points to, or the records pointing back.
3. **Slow connection setup**: filling in host, port, user, password and database instead of pasting a URL.

## Solution

| Problem | Approach |
| --- | --- |
| Runtime dependency | Go compiles to a single binary per OS (macOS, Windows, Linux); nothing else to install |
| Slow relational browsing | FK cells render as links: hover to preview the referenced row, click to open it in a side panel with breadcrumbs; each row lists the tables referencing it, with counts |
| Slow connection setup | Paste a connection string (`postgres://…`, `mysql://…`, `sqlite:///…`) or point to a `.env` file's `DATABASE_URL`; it is parsed into an editable form |

### MVP scope

1. Connect to PostgreSQL, MySQL and SQLite via connection string or form; passwords stored in the OS keychain; SSH tunnel support.
2. Schema/table sidebar; data grid with pagination, filtering and sorting.
3. Two-way foreign key navigation.
4. Inline cell editing with a SQL preview of pending changes before commit.
5. SQL editor with schema-aware autocomplete, query history, CSV/JSON export.

**Later:** SQL Server, MongoDB, Redis, ERD generated from schema, schema diff.

## Architecture

```
┌────────────────────────────────────────────────────────┐
│ Frontend (Svelte + TypeScript in OS webview)           │
│   Data grid · SQL editor · FK panel                    │
└───────────────▲────────────────────────────────────────┘
                │ Wails bindings (call Go funcs, receive events)
┌───────────────▼────────────────────────────────────────┐
│ Go core                                                │
│   Connections · URL parser · Schema + FK · Query       │
└───────────────┬────────────────────────────────────────┘
                │ common Driver interface
┌───────────────▼────────────────────────────────────────┐
│ Adapters & storage                                     │
│   PostgreSQL · MySQL · SQLite · OS keychain            │
└────────────────────────────────────────────────────────┘
```

All database access, connection string parsing and FK lookups live in Go. FK lookups are batched per page (`WHERE id IN (…)`) to avoid N+1 queries. The frontend only renders and calls bindings.

## Tech stack

| Layer | Choice |
| --- | --- |
| Desktop shell | [Wails v3](https://github.com/wailsapp/wails) |
| Backend | Go |
| Frontend | Svelte 5 + TypeScript |
| Data grid | TanStack Table + TanStack Virtual |
| SQL editor | CodeMirror 6 |
| PostgreSQL driver | `jackc/pgx` v5 |
| MySQL / MariaDB driver | `go-sql-driver/mysql` |
| SQLite driver | `modernc.org/sqlite` (pure Go, no CGO) |
| Secrets | `zalando/go-keyring` |
| SSH tunnel | `golang.org/x/crypto/ssh` |
| Testing | `testcontainers-go` |
| Build & release | Wails CLI + GitHub Actions |
