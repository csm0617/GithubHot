package model

import "time"

type Repository struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Owner        string    `json:"owner"`
	Description  string    `json:"description"`
	Stars        int       `json:"stars"`
	Forks        int       `json:"forks"`
	Language     string    `json:"language"`
	URL          string    `json:"url"`
	Period       string    `json:"period"`
	StarVelocity int       `json:"star_velocity"`
	ScrapedAt    time.Time `json:"scraped_at"`
}
