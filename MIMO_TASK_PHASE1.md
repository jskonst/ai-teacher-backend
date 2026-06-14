# AI Teacher Backend — Фаза 1: Доработка Go Proxy

Проект: `github.com/jskonst/ai-teacher-backend`
Стек: Go 1.22, chi, SQLite

## Текущее состояние

- `cmd/server/main.go` — Chi роутер с health check, CORS
- `internal/model/user.go` — User модель (admin/user/trial, лимиты)
- `migrations/001_create_users.sql` — SQLite DDL
- Нет репозитория, нет хендлеров, нет лимитера

## Что нужно сделать

### 1. Модель Usage (internal/model/usage.go + migrations/002_create_usage.sql)

```go
type UsageLog struct {
    ID         int64   `json:"id" db:"id"`
    UserID     int64   `json:"user_id" db:"user_id"`
    Action     string  `json:"action" db:"action"`         // "generate", "chat", "parse_pdf", "proxy"
    TokensUsed int64   `json:"tokens_used" db:"tokens_used"`
    Cost       float64 `json:"cost" db:"cost"`             // cost in USD (для мониторинга)
    Endpoint   string  `json:"endpoint" db:"endpoint"`     // OpenMAIC endpoint
    StatusCode int     `json:"status_code" db:"status_code"`
    CreatedAt  string  `json:"created_at" db:"created_at"`
}
```

Миграция (002_create_usage.sql):
```sql
CREATE TABLE IF NOT EXISTS usage_logs (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id         INTEGER NOT NULL,
    action          TEXT NOT NULL,
    tokens_used     INTEGER NOT NULL DEFAULT 0,
    cost            REAL NOT NULL DEFAULT 0,
    endpoint        TEXT NOT NULL DEFAULT '',
    status_code     INTEGER NOT NULL DEFAULT 0,
    created_at      TEXT NOT NULL DEFAULT (datetime('now')),
    FOREIGN KEY (user_id) REFERENCES users(id)
);
CREATE INDEX IF NOT EXISTS idx_usage_user_date ON usage_logs(user_id, created_at);
```

### 2. Repository (internal/repository/)

Создать интерфейс `Repository` и SQLite реализацию:

```go
type Repository interface {
    // Users
    GetUser(ctx context.Context, id int64) (*model.User, error)
    CreateUser(ctx context.Context, user *model.User) error
    UpdateUser(ctx context.Context, user *model.User) error
    ListUsers(ctx context.Context) ([]model.User, error)
    
    // Usage
    LogUsage(ctx context.Context, log *model.UsageLog) error
    GetUserUsage(ctx context.Context, userID int64, date string) ([]model.UsageLog, error)
    GetUserTodayTokens(ctx context.Context, userID int64) (int64, error)
    
    // Daily reset
    ResetDailyCounts(ctx context.Context) error
    Close() error
}
```

SQLite реализация (repository/sqlite.go):
- Использовать `database/sql` + `github.com/mattn/go-sqlite3`
- `NewSQLiteRepository(dbPath)` — открывает/создаёт БД
- На запуске применяет миграции из папки migrations/
- GetUserTodayTokens — SELECT COALESCE(SUM(tokens_used), 0) FROM usage_logs WHERE user_id = ? AND date(created_at) = date('now')

### 3. OpenMAIC HTTP клиент (service/openmaic.go)

```go
type OpenMAICClient struct {
    baseURL string    // OpenMAIC URL (из OPENMAIC_URL env)
    client  *http.Client
}

func NewOpenMAICClient(baseURL string) *OpenMAICClient

// GenerateCourse — вызывает POST /api/generate
// Принимает тему/текст, возвращает сгенерированный курс
func (c *OpenMAICClient) GenerateCourse(ctx context.Context, topic string, pdfContent []byte) (*GenerateResult, error)

// GenerateClassroom — вызывает POST /api/generate-classroom
func (c *OpenMAICClient) GenerateClassroom(ctx context.Context, request GenerateClassroomRequest) (*ClassroomResult, error)

// Chat — вызывает POST /api/chat
func (c *OpenMAICClient) Chat(ctx context.Context, request ChatRequest) (*ChatResponse, error)

// ParsePDF — вызывает POST /api/parse-pdf
func (c *OpenMAICClient) ParsePDF(ctx context.Context, pdfData []byte) (*ParseResult, error)

// Health — проверяет OpenMAIC
func (c *OpenMAICClient) Health(ctx context.Context) error
```

Структуры ответов — простые, с JSON-тегами, соответствующие формату OpenMAIC API.

### 4. Handler: Proxy (handler/proxy.go + handler/routes.go)

```go
func SetupRoutes(r chi.Router, repo repository.Repository, openmaic *service.OpenMAICClient, limiter *service.RateLimiter)
```

Эндпоинты:

**POST /api/v1/proxy/generate**
- Body: {user_id: int, topic: string, pdf_base64: string?}
- Проверяет: пользователь существует? есть лимит?
- Вызывает repo.GetUserTodayTokens → сравнивает с user.DailyLimit
- Вызывает OpenMAIC.GenerateCourse
- Логирует использование (repo.LogUsage)
- Возвращает результат генерации

**GET /api/v1/users/{id}**
- Возвращает пользователя

**POST /api/v1/users**
- Создаёт пользователя

**PUT /api/v1/users/{id}**
- Обновляет пользователя (лимиты, роль)

**GET /api/v1/admin/users**
- Список пользователей (только admin токен)

**GET /api/v1/admin/stats**
- Статистика использования (сегодняшние токены, запросы, топ пользователей)

### 5. Rate limiter (service/limiter.go + middleware)

```go
type RateLimiter struct {
    repo repository.Repository
    mu   sync.Mutex
}

func NewRateLimiter(repo repository.Repository) *RateLimiter

// Check — проверяет, может ли пользователь сделать запрос
// Возвращает: allowed bool, reason string
func (l *RateLimiter) Check(ctx context.Context, userID int64) (bool, string, error)
```

Логика:
- Получить пользователя из repo
- Проверить rate_limit_sec (время между запросами — хранить lastRequest в map[int64]time.Time)
- Если daily_limit != -1: проверить repo.GetUserTodayTokens < user.DailyLimit
- Если daily_limit = -1: безлимит (admin)
- Записать время последнего запроса

Middleware (middleware/ratelimit.go):
```go
func RateLimit(limiter *service.RateLimiter) func(http.Handler) http.Handler
```
- Принимает `X-User-ID` заголовок
- Вызывает limiter.Check
- Если не allowed → 429 Too Many Requests с JSON-телом {error: reason}

Также добавить middleware/auth.go:
```go
func AdminAuth(next http.Handler) http.Handler
```
- Проверяет X-Admin-Token (из ADMIN_TOKEN env)

### 6. Daily reset (сервис обнуления)

В main.go добавить горутину:
```go
func startDailyReset(repo repository.Repository) {
    for {
        now := time.Now()
        next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
        time.Sleep(time.Until(next))
        repo.ResetDailyCounts(context.Background())
        log.Println("Daily counts reset")
    }
}
```

### 7. Обновить main.go

```go
func main() {
    // Подключение к SQLite
    dsn := os.Getenv("DB_PATH")
    if dsn == "" { dsn = "data/ai-teacher.db" }
    repo := repository.NewSQLiteRepository(dsn)
    defer repo.Close()
    
    // OpenMAIC клиент
    openmaicURL := os.Getenv("OPENMAIC_URL")
    if openmaicURL == "" { openmaicURL = "http://localhost:3000" }
    openmaic := service.NewOpenMAICClient(openmaicURL)
    
    // Rate limiter
    limiter := service.NewRateLimiter(repo)
    
    // Роутинг
    r := chi.NewRouter()
    r.Use(middleware.Logger)
    r.Use(middleware.Recoverer)
    r.Use(middleware.RequestID)
    r.Use(cors.Handler(...))
    r.Use(ratelimit.RateLimit(limiter))
    
    // Routes
    handler.SetupRoutes(r, repo, openmaic, limiter)
    
    // Daily reset
    go startDailyReset(repo)
    
    // ... Graceful shutdown
    port := os.Getenv("PORT")
    if port == "" { port = "8080" }
    log.Printf("Starting on :%s", port)
    log.Fatal(http.ListenAndServe(":"+port, r))
}
```

### 8. Обновить go.mod

Добавить: `github.com/mattn/go-sqlite3`

### 9. .env.example

Обновить:
```
PORT=8080
DB_PATH=data/ai-teacher.db
OPENMAIC_URL=http://localhost:3000
ADMIN_TOKEN=your-admin-secret
```

### 10. Makefile / Dockerfile

Makefile с целями: build, run, test
Dockerfile — multi-stage, golang:1.22-alpine

## ВАЖНО
- Не удалять существующий код — только добавлять и дорабатывать
- main.go уже есть — его нужно расширить, не переписывать с нуля
- User модель уже есть — не менять её, только добавить Usage
- go build ./... должен проходить
- go vet ./... без ошибок