# AI Teacher Backend

Go backend proxy for multi-tenant AI-powered visual novel generation.
Inspired by Paper2Gal.

## Quick Start

```bash
cp .env.example .env
# Edit .env with your GEMINI_API_KEY
go run ./cmd/server/
```

## API

### `POST /api/v1/generate`
Send text → get visual novel content back (Gemini-powered).

### `POST /api/v1/generate/pdf`
Upload PDF → extract text → generate.

### `GET /api/v1/users/:id`
Get user config.

### `PUT /api/v1/users/:id`
Update user config (model, limits).

## Environment Variables

| Variable | Required | Default |
|----------|----------|---------|
| GEMINI_API_KEY | Yes | — |
| DATABASE_URL | No | sqlite://data.db |
| PORT | No | 8080 |

## License

MIT
