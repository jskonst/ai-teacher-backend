# Serena Rules for AI Teacher Backend

## Code Style
- Use `net/http` + `chi` router, no full frameworks (gin/echo)
- SQL via raw queries or `sqlx`, no ORM
- All errors returned as JSON `{"error": "message"}`
- Handlers are thin — logic goes in `service/`
- Context propagation for user ID, limits, cancellation

## Architecture Rules
- NEVER log or expose the Gemini API key
- Rate limiting middleware checks Redis/in-memory counter
- All user-scoped data includes `user_id` in the URL path
- Migrations are idempotent SQL files

## Testing
- Go's `testing` package, table-driven tests
- Mock Gemini responses for unit tests
- Integration tests use in-memory SQLite

## Security
- API key from env var `GEMINI_API_KEY` only
- CORS restricted in production
- No reflection, no `interface{}` without purpose
