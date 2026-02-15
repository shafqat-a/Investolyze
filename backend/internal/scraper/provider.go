package scraper

import (
	"context"
)

// ScrapedListing holds raw data from a single scraped listing.
type ScrapedListing struct {
	ExternalID  string
	Title       string
	URL         string
	AskingPrice *float64
	Revenue     *float64
	Profit      *float64
	ListingType string
	// RawContent stores unstructured data (descriptions, HTML, etc.) for MongoDB.
	RawContent map[string]any
}

// Provider is the interface every scraping source must implement.
type Provider interface {
	// Slug returns the unique identifier for this provider (e.g. "flippa").
	Slug() string
	// Scrape fetches listings from the source. The config JSON comes from the DB.
	Scrape(ctx context.Context, config string) ([]ScrapedListing, error)
}
