package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/youruser/githubhot/internal/model"
)

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

func (r *SQLiteRepository) GetByID(ctx context.Context, id string) (*model.Repository, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, name, owner, description, stars, forks, language, url, period, star_velocity, scraped_at
		FROM repos
		WHERE id = ?
		ORDER BY scraped_at DESC
		LIMIT 1`, id)

	var repo model.Repository
	err := row.Scan(&repo.ID, &repo.Name, &repo.Owner, &repo.Description,
		&repo.Stars, &repo.Forks, &repo.Language, &repo.URL,
		&repo.Period, &repo.StarVelocity, &repo.ScrapedAt)
	if err != nil {
		return nil, err
	}
	return &repo, nil
}

func (r *SQLiteRepository) GetByIDAndPeriod(ctx context.Context, id string, period string) (*model.Repository, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, name, owner, description, stars, forks, language, url, period, star_velocity, scraped_at
		FROM repos
		WHERE id = ? AND period = ?`, id, period)

	var repo model.Repository
	err := row.Scan(&repo.ID, &repo.Name, &repo.Owner, &repo.Description,
		&repo.Stars, &repo.Forks, &repo.Language, &repo.URL,
		&repo.Period, &repo.StarVelocity, &repo.ScrapedAt)
	if err != nil {
		return nil, err
	}
	return &repo, nil
}

func (r *SQLiteRepository) GetByLanguage(ctx context.Context, period string, language string, limit int) ([]model.Repository, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, owner, description, stars, forks, language, url, period, star_velocity, scraped_at
		FROM repos
		WHERE period = ? AND language = ?
		ORDER BY stars DESC LIMIT ?`, period, language, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanRepos(rows)
}

func (r *SQLiteRepository) GetTrending(ctx context.Context, period string, limit int) ([]model.Repository, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, owner, description, stars, forks, language, url, period, star_velocity, scraped_at
		FROM repos
		WHERE period = ?
		ORDER BY star_velocity DESC, stars DESC LIMIT ?`, period, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanRepos(rows)
}

func (r *SQLiteRepository) Create(ctx context.Context, repo model.Repository) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO repos (id, name, owner, description, stars, forks, language, url, period, star_velocity, scraped_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id, period) DO UPDATE SET
			name = excluded.name,
			owner = excluded.owner,
			description = excluded.description,
			stars = excluded.stars,
			forks = excluded.forks,
			language = excluded.language,
			url = excluded.url,
			star_velocity = excluded.star_velocity,
			scraped_at = excluded.scraped_at`,
		repo.ID, repo.Name, repo.Owner, repo.Description,
		repo.Stars, repo.Forks, repo.Language, repo.URL, repo.Period,
		repo.StarVelocity, repo.ScrapedAt)
	return err
}

func (r *SQLiteRepository) CreateBatch(ctx context.Context, repos []model.Repository) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO repos (id, name, owner, description, stars, forks, language, url, period, star_velocity, scraped_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id, period) DO UPDATE SET
			name = excluded.name,
			owner = excluded.owner,
			description = excluded.description,
			stars = excluded.stars,
			forks = excluded.forks,
			language = excluded.language,
			url = excluded.url,
			star_velocity = excluded.star_velocity,
			scraped_at = excluded.scraped_at`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, repo := range repos {
		_, err := stmt.ExecContext(ctx,
			repo.ID, repo.Name, repo.Owner, repo.Description,
			repo.Stars, repo.Forks, repo.Language, repo.URL, repo.Period,
			repo.StarVelocity, repo.ScrapedAt)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *SQLiteRepository) DeleteOlderThan(ctx context.Context, t time.Time) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM repos WHERE scraped_at < ?`, t)
	return err
}

func scanRepos(rows *sql.Rows) ([]model.Repository, error) {
	var repos []model.Repository
	for rows.Next() {
		var repo model.Repository
		err := rows.Scan(&repo.ID, &repo.Name, &repo.Owner, &repo.Description,
			&repo.Stars, &repo.Forks, &repo.Language, &repo.URL,
			&repo.Period, &repo.StarVelocity, &repo.ScrapedAt)
		if err != nil {
			return nil, err
		}
		repos = append(repos, repo)
	}
	return repos, rows.Err()
}
