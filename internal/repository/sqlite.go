package repository

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/mattn/go-sqlite3"
	"github.com/jskonst/ai-teacher-backend/internal/model"
)

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(dbPath string) (*SQLiteRepository, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}

	repo := &SQLiteRepository{db: db}
	if err := repo.runMigrations(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrations: %w", err)
	}

	return repo, nil
}

func (r *SQLiteRepository) runMigrations() error {
	entries, err := os.ReadDir("migrations")
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read migrations dir: %w", err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, filepath.Join("migrations", e.Name()))
		}
	}
	sort.Strings(files)

	for _, f := range files {
		content, err := os.ReadFile(f)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", f, err)
		}
		if _, err := r.db.Exec(string(content)); err != nil {
			return fmt.Errorf("exec migration %s: %w", f, err)
		}
	}

	return nil
}

func (r *SQLiteRepository) GetUser(ctx context.Context, id int64) (*model.User, error) {
	u := &model.User{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, role, preferred_model, daily_limit, rate_limit_sec, created_at, daily_count
		 FROM users WHERE id = ?`, id,
	).Scan(&u.ID, &u.Role, &u.PreferredModel, &u.DailyLimit, &u.RateLimitSec, &u.CreatedAt, &u.DailyCount)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return u, nil
}

func (r *SQLiteRepository) CreateUser(ctx context.Context, user *model.User) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO users (id, role, preferred_model, daily_limit, rate_limit_sec)
		 VALUES (?, ?, ?, ?, ?)`,
		user.ID, user.Role, user.PreferredModel, user.DailyLimit, user.RateLimitSec,
	)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) UpdateUser(ctx context.Context, user *model.User) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET role = ?, preferred_model = ?, daily_limit = ?, rate_limit_sec = ? WHERE id = ?`,
		user.Role, user.PreferredModel, user.DailyLimit, user.RateLimitSec, user.ID,
	)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) ListUsers(ctx context.Context) ([]model.User, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, role, preferred_model, daily_limit, rate_limit_sec, created_at, daily_count FROM users ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Role, &u.PreferredModel, &u.DailyLimit, &u.RateLimitSec, &u.CreatedAt, &u.DailyCount); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *SQLiteRepository) LogUsage(ctx context.Context, log *model.UsageLog) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO usage_logs (user_id, action, tokens_used, cost, endpoint, status_code)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		log.UserID, log.Action, log.TokensUsed, log.Cost, log.Endpoint, log.StatusCode,
	)
	if err != nil {
		return fmt.Errorf("log usage: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) GetUserUsage(ctx context.Context, userID int64, date string) ([]model.UsageLog, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, action, tokens_used, cost, endpoint, status_code, created_at
		 FROM usage_logs WHERE user_id = ? AND date(created_at) = ? ORDER BY created_at DESC`,
		userID, date,
	)
	if err != nil {
		return nil, fmt.Errorf("get user usage: %w", err)
	}
	defer rows.Close()

	var logs []model.UsageLog
	for rows.Next() {
		var l model.UsageLog
		if err := rows.Scan(&l.ID, &l.UserID, &l.Action, &l.TokensUsed, &l.Cost, &l.Endpoint, &l.StatusCode, &l.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan usage log: %w", err)
		}
		logs = append(logs, l)
	}
	return logs, rows.Err()
}

func (r *SQLiteRepository) GetUserTodayTokens(ctx context.Context, userID int64) (int64, error) {
	var total sql.NullInt64
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(tokens_used), 0) FROM usage_logs WHERE user_id = ? AND date(created_at) = date('now')`,
		userID,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("get today tokens: %w", err)
	}
	return total.Int64, nil
}

func (r *SQLiteRepository) ResetDailyCounts(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET daily_count = 0`)
	if err != nil {
		return fmt.Errorf("reset daily counts: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}
