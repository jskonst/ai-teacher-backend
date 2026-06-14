package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jskonst/ai-teacher-backend/internal/repository"
)

type RateLimiter struct {
	repo        repository.Repository
	mu          sync.Mutex
	lastRequest map[int64]time.Time
}

func NewRateLimiter(repo repository.Repository) *RateLimiter {
	return &RateLimiter{
		repo:        repo,
		lastRequest: make(map[int64]time.Time),
	}
}

func (l *RateLimiter) Check(ctx context.Context, userID int64) (bool, string, error) {
	user, err := l.repo.GetUser(ctx, userID)
	if err != nil {
		return false, "", fmt.Errorf("get user: %w", err)
	}
	if user == nil {
		return false, "user not found", nil
	}

	if user.RateLimitSec > 0 {
		l.mu.Lock()
		last, exists := l.lastRequest[userID]
		l.mu.Unlock()

		if exists {
			elapsed := time.Since(last)
			if elapsed < time.Duration(user.RateLimitSec)*time.Second {
				return false, "rate limit exceeded", nil
			}
		}
	}

	if user.DailyLimit != -1 {
		tokens, err := l.repo.GetUserTodayTokens(ctx, userID)
		if err != nil {
			return false, "", fmt.Errorf("get today tokens: %w", err)
		}
		if int(tokens) >= user.DailyLimit {
			return false, "daily limit exceeded", nil
		}
	}

	l.mu.Lock()
	l.lastRequest[userID] = time.Now()
	l.mu.Unlock()

	return true, "", nil
}
