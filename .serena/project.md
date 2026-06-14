# AI Teacher Backend

Go backend proxy for AI Teacher — a service that turns PDFs/articles into
interactive visual novel–style learning content (inspired by Paper2Gal).

## Architecture

```
Telegram/Hermes → Go Backend (this repo) → Gemini API (server-side key)
                     ↕
               SQLite/PostgreSQL
               ─ users (multi-tenant)
               ─ limits (per-user daily/model/rate)
               ─ preferred_model
```

## Stack

- **Language:** Go 1.22+
- **Framework:** net/http (stdlib) + chi router
- **Database:** SQLite (via `modernc.org/sqlite`) or PostgreSQL
- **Auth:** Telegram user ID
- **AI:** Google Gemini API (server-side key only, never exposed)
- **Deploy:** single binary, Docker optional

## Features (MVP)

1. **PROXY** — receive text/PDF → forward to Gemini → return JSON
2. **MULTI-TENANT** — users table, per-user config
3. **LIMITS** — daily cap, model cap, rate limiting
4. **MODEL SELECTION** — each user picks their model (gemini flash/pro, etc.)
5. **TELEGRAM BOT** — receive PDF, send back visual novel content

## Users

| Field | Type | Description |
|-------|------|-------------|
| id | int64 | Telegram user ID |
| role | string | admin / user / trial |
| preferred_model | string | e.g. gemini-2.0-flash |
| daily_limit | int | requests/day (-1 = unlimited) |
| rate_limit_sec | int | min seconds between requests |
| created_at | datetime | |
| daily_count | int | resets daily |

## Key Rules

- **API key NEVER leaves the server.** The frontend/Telegram talks only to this proxy.
- Rate limits are enforced per-user, not globally.
- Admin users bypass all limits.
- Daily counters reset via cron.

## Directories

```
├── cmd/
│   └── server/        main.go entry point
├── internal/
│   ├── handler/       HTTP handlers
│   ├── middleware/     auth, rate-limit, cors
│   ├── model/         DB models / structs
│   ├── repository/    data access layer
│   ├── service/       business logic
│   └── ai/            Gemini client wrapper
├── migrations/        SQL migrations
├── .serena/           Serena MCP context
└── go.mod
```
