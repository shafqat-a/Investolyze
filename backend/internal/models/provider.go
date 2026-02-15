package models

import "time"

type Provider struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	BaseURL     string    `json:"base_url"`
	Enabled     bool      `json:"enabled"`
	Config      string    `json:"config"` // JSON blob for provider-specific settings
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
