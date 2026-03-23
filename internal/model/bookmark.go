package model

import "time"

type Bookmark struct {
	ID        string    `json:"id"`
	RepoID    string    `json:"repo_id"`
	CreatedAt time.Time `json:"created_at"`
}

type BookmarkedRepo struct {
	Bookmark
	Repo Repository `json:"repo"`
}
