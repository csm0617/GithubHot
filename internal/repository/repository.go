package repository

import (
	"context"
	"time"

	"github.com/youruser/githubhot/internal/model"
)

type Repository interface {
	GetByID(ctx context.Context, id string) (*model.Repository, error)
	GetByIDAndPeriod(ctx context.Context, id string, period string) (*model.Repository, error)
	GetByLanguage(ctx context.Context, period string, language string, limit int) ([]model.Repository, error)
	GetTrending(ctx context.Context, period string, limit int) ([]model.Repository, error)
	Create(ctx context.Context, repo model.Repository) error
	CreateBatch(ctx context.Context, repos []model.Repository) error
	DeleteOlderThan(ctx context.Context, t time.Time) error
}

type BookmarkRepository interface {
	GetAll(ctx context.Context) ([]model.BookmarkedRepo, error)
	Create(ctx context.Context, repoID string) error
	Delete(ctx context.Context, id string) error
}
