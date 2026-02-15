package flippa

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/shafqat-a/Investolyze/backend/internal/scraper"
)

// FlippaConfig holds provider-specific settings stored as JSON in the DB.
type FlippaConfig struct {
	SearchURL  string   `json:"search_url"`
	MaxPages   int      `json:"max_pages"`
	Categories []string `json:"categories"`
}

type Provider struct {
	email    string
	password string
}

func New(email, password string) *Provider {
	return &Provider{email: email, password: password}
}

func (p *Provider) Slug() string {
	return "flippa"
}

// stateRegex matches `const STATE = {...};` in the HTML, capturing the JSON object.
var stateRegex = regexp.MustCompile(`const\s+STATE\s*=\s*({.+?})\s*;`)

// statePayload represents the top-level structure of the embedded STATE JSON.
type statePayload struct {
	Results []flippaListing `json:"results"`
}

// flippaListing maps the fields we care about from each entry in STATE.results[].
type flippaListing struct {
	ID              string  `json:"id"`
	ListingURL      string  `json:"listing_url"`
	Title           string  `json:"title"`
	Price           float64 `json:"price"`
	Status          string  `json:"status"`
	PropertyType    string  `json:"property_type"`
	ProfitAverage   string  `json:"profit_average"`
	RevenueMultiple float64 `json:"revenue_multiple"`
	SaleMethod      string  `json:"sale_method"`
	CountryName     string  `json:"country_name"`
	Category        string  `json:"category"`
	Monetization    string  `json:"monetization"`
}

func (p *Provider) Scrape(ctx context.Context, configJSON string) ([]scraper.ScrapedListing, error) {
	cfg := FlippaConfig{
		SearchURL: "https://flippa.com/search",
		MaxPages:  1,
	}
	if configJSON != "" && configJSON != "{}" {
		if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
			return nil, fmt.Errorf("flippa: invalid config: %w", err)
		}
	}

	client, err := p.buildClient()
	if err != nil {
		return nil, fmt.Errorf("flippa: failed to build HTTP client: %w", err)
	}

	var listings []scraper.ScrapedListing

	for page := 1; page <= cfg.MaxPages; page++ {
		select {
		case <-ctx.Done():
			return listings, ctx.Err()
		default:
		}

		pageURL := fmt.Sprintf("%s?page=%d", cfg.SearchURL, page)
		pageListing, err := p.scrapePage(ctx, client, pageURL)
		if err != nil {
			log.Printf("flippa: error scraping page %d: %v", page, err)
			continue
		}
		listings = append(listings, pageListing...)
		log.Printf("flippa: page %d returned %d listings", page, len(pageListing))
	}

	return listings, nil
}

// buildClient creates an http.Client with a cookie jar. If credentials are
// configured, it logs in first so the jar carries the session cookie.
func (p *Provider) buildClient() (*http.Client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Jar: jar}

	if p.email != "" && p.password != "" {
		if err := p.login(client); err != nil {
			return nil, fmt.Errorf("login failed: %w", err)
		}
	}

	return client, nil
}

// login authenticates with Flippa via a form POST.
func (p *Provider) login(client *http.Client) error {
	loginURL := "https://flippa.com/users/sign_in"
	form := url.Values{
		"user[email]":    {p.email},
		"user[password]": {p.password},
	}

	resp, err := client.PostForm(loginURL, form)
	if err != nil {
		return fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()
	// Drain body so the connection can be reused.
	io.Copy(io.Discard, resp.Body)

	if resp.StatusCode >= 400 {
		return fmt.Errorf("login returned status %d", resp.StatusCode)
	}

	log.Println("flippa: login request completed")
	return nil
}

// scrapePage fetches a single search page, extracts the embedded STATE JSON,
// and converts the results into ScrapedListing values.
func (p *Provider) scrapePage(ctx context.Context, client *http.Client, pageURL string) ([]scraper.ScrapedListing, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", pageURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s returned status %d", pageURL, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	return extractListings(body)
}

// extractListings parses the STATE JSON from the raw HTML and maps each result
// to a ScrapedListing.
func extractListings(html []byte) ([]scraper.ScrapedListing, error) {
	match := stateRegex.Find(html)
	if match == nil {
		return nil, fmt.Errorf("could not find STATE variable in HTML")
	}

	// Extract just the JSON object from the match.
	sub := stateRegex.FindSubmatch(html)
	if len(sub) < 2 {
		return nil, fmt.Errorf("could not extract JSON from STATE variable")
	}

	var state statePayload
	if err := json.Unmarshal(sub[1], &state); err != nil {
		return nil, fmt.Errorf("unmarshal STATE JSON: %w", err)
	}

	listings := make([]scraper.ScrapedListing, 0, len(state.Results))
	for _, r := range state.Results {
		if r.ID == "" {
			continue
		}

		l := scraper.ScrapedListing{
			ExternalID:  r.ID,
			Title:       r.Title,
			URL:         r.ListingURL,
			ListingType: r.PropertyType,
			RawContent:  make(map[string]any),
		}

		if r.Price > 0 {
			price := r.Price
			l.AskingPrice = &price
		}

		if prof := parseCommaNumber(r.ProfitAverage); prof != nil {
			l.Profit = prof
		}

		// Store the full raw listing object for MongoDB.
		rawBytes, _ := json.Marshal(r)
		var rawMap map[string]any
		json.Unmarshal(rawBytes, &rawMap)
		l.RawContent = rawMap

		listings = append(listings, l)
	}

	return listings, nil
}

// parseCommaNumber parses a comma-formatted number string like "14,112" to a float64.
func parseCommaNumber(s string) *float64 {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ",", "")
	if s == "" || s == "-" || s == "N/A" {
		return nil
	}
	val, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &val
}
