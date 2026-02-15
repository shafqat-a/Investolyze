package models

import "time"

type Listing struct {
	ID              int64     `json:"id"`
	ProviderID      int64     `json:"provider_id"`
	ExternalID      string    `json:"external_id"`
	Title           string    `json:"title"`
	URL             string    `json:"url"`
	AskingPrice     *float64  `json:"asking_price,omitempty"`
	Revenue         *float64  `json:"revenue,omitempty"`
	Profit          *float64  `json:"profit,omitempty"`
	ListingType     string    `json:"listing_type"`
	Status          string    `json:"status"`
	ScrapedAt       time.Time `json:"scraped_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
