package repository

import (
	"context"

	"github.com/jskonst/ai-teacher-backend/internal/model"
)

type Repository interface {
	GetUser(ctx context.Context, id int64) (*model.User, error)
	CreateUser(ctx context.Context, user *model.User) error
	UpdateUser(ctx context.Context, user *model.User) error
	ListUsers(ctx context.Context) ([]model.User, error)

	LogUsage(ctx context.Context, log *model.UsageLog) error
	GetUserUsage(ctx context.Context, userID int64, date string) ([]model.UsageLog, error)
	GetUserTodayTokens(ctx context.Context, userID int64) (int64, error)

	ResetDailyCounts(ctx context.Context) error
	Close() error
}
