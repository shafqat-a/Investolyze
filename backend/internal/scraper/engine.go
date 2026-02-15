package scraper

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Engine manages provider registration and scrape execution.
type Engine struct {
	mu        sync.RWMutex
	providers map[string]Provider
	pg        *pgxpool.Pool
	mongoDB   *mongo.Database
}

func NewEngine(pg *pgxpool.Pool, mongoDB *mongo.Database) *Engine {
	return &Engine{
		providers: make(map[string]Provider),
		pg:        pg,
		mongoDB:   mongoDB,
	}
}

// Register adds a provider to the engine.
func (e *Engine) Register(p Provider) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.providers[p.Slug()] = p
}

// GetProvider returns a registered provider by slug.
func (e *Engine) GetProvider(slug string) (Provider, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	p, ok := e.providers[slug]
	return p, ok
}

// RunScrape executes a scrape for the given provider and persists results.
func (e *Engine) RunScrape(ctx context.Context, providerID int64, slug, config string) (int, error) {
	p, ok := e.GetProvider(slug)
	if !ok {
		return 0, fmt.Errorf("provider %q not registered", slug)
	}

	listings, err := p.Scrape(ctx, config)
	if err != nil {
		return 0, fmt.Errorf("scrape failed for %q: %w", slug, err)
	}

	stored := 0
	for _, l := range listings {
		if err := e.storeListing(ctx, providerID, l); err != nil {
			log.Printf("Failed to store listing %s: %v", l.ExternalID, err)
			continue
		}
		stored++
	}

	return stored, nil
}

func (e *Engine) storeListing(ctx context.Context, providerID int64, l ScrapedListing) error {
	now := time.Now()

	// Upsert into PostgreSQL
	_, err := e.pg.Exec(ctx, `
		INSERT INTO listings (provider_id, external_id, title, url, asking_price, revenue, profit, listing_type, status, scraped_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'active', $9, $9, $9)
		ON CONFLICT (provider_id, external_id) DO UPDATE SET
			title = EXCLUDED.title,
			url = EXCLUDED.url,
			asking_price = EXCLUDED.asking_price,
			revenue = EXCLUDED.revenue,
			profit = EXCLUDED.profit,
			listing_type = EXCLUDED.listing_type,
			scraped_at = EXCLUDED.scraped_at,
			updated_at = EXCLUDED.updated_at
	`, providerID, l.ExternalID, l.Title, l.URL, l.AskingPrice, l.Revenue, l.Profit, l.ListingType, now)
	if err != nil {
		return fmt.Errorf("pg upsert: %w", err)
	}

	// Store raw content in MongoDB
	if len(l.RawContent) > 0 {
		coll := e.mongoDB.Collection("listing_content")
		doc := map[string]any{
			"provider_id": providerID,
			"external_id": l.ExternalID,
			"content":     l.RawContent,
			"scraped_at":  now,
		}
		_, err := coll.InsertOne(ctx, doc)
		if err != nil {
			return fmt.Errorf("mongo insert: %w", err)
		}
	}

	return nil
}
