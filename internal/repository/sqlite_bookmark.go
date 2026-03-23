package repository

import (
	"context"
	"database/sql"

	"github.com/youruser/githubhot/internal/model"
)

type SQLiteBookmarkRepository struct {
	db *sql.DB
}

func NewSQLiteBookmarkRepository(db *sql.DB) *SQLiteBookmarkRepository {
	return &SQLiteBookmarkRepository{db: db}
}

func (r *SQLiteBookmarkRepository) GetAll(ctx context.Context) ([]model.BookmarkedRepo, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT b.id, b.repo_id, b.created_at,
			r.id, r.name, r.owner, r.description, r.stars, r.forks, r.language, r.url, r.period, r.star_velocity, r.scraped_at
		FROM bookmarks b
		JOIN repos r ON b.repo_id = r.id
			AND r.scraped_at = (
				SELECT MAX(scraped_at)
				FROM repos latest
				WHERE latest.id = b.repo_id
			)
		ORDER BY b.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.BookmarkedRepo
	for rows.Next() {
		var br model.BookmarkedRepo
		err := rows.Scan(
			&br.ID, &br.RepoID, &br.CreatedAt,
			&br.Repo.ID, &br.Repo.Name, &br.Repo.Owner, &br.Repo.Description,
			&br.Repo.Stars, &br.Repo.Forks, &br.Repo.Language, &br.Repo.URL, &br.Repo.Period,
			&br.Repo.StarVelocity, &br.Repo.ScrapedAt)
		if err != nil {
			return nil, err
		}
		results = append(results, br)
	}
	return results, rows.Err()
}

func (r *SQLiteBookmarkRepository) Create(ctx context.Context, repoID string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO bookmarks (repo_id) VALUES (?)`, repoID)
	return err
}

func (r *SQLiteBookmarkRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM bookmarks WHERE id = ?`, id)
	return err
}
