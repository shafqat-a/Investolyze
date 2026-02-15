package flippa

import (
	"testing"
)

func TestExtractListings(t *testing.T) {
	html := []byte(`
		<html><head></head><body>
		<script>
		const STATE = {"results":[{"id":"12244487","listing_url":"https://flippa.com/12244487","title":"Test Store","price":519000,"status":"open","property_type":"Ecommerce","profit_average":"14,112","revenue_multiple":0.3,"sale_method":"classified","country_name":"United Arab Emirates","category":"Home and Garden","monetization":"Dropshipping"},{"id":"99999","listing_url":"https://flippa.com/99999","title":"Another Listing","price":25000,"status":"open","property_type":"SaaS","profit_average":"2,500","revenue_multiple":1.2,"sale_method":"auction","country_name":"US","category":"Tech","monetization":"Subscription"}]};
		</script>
		</body></html>
	`)

	listings, err := extractListings(html)
	if err != nil {
		t.Fatalf("extractListings failed: %v", err)
	}

	if len(listings) != 2 {
		t.Fatalf("expected 2 listings, got %d", len(listings))
	}

	l := listings[0]
	if l.ExternalID != "12244487" {
		t.Errorf("ExternalID = %q, want %q", l.ExternalID, "12244487")
	}
	if l.Title != "Test Store" {
		t.Errorf("Title = %q, want %q", l.Title, "Test Store")
	}
	if l.URL != "https://flippa.com/12244487" {
		t.Errorf("URL = %q, want %q", l.URL, "https://flippa.com/12244487")
	}
	if l.ListingType != "Ecommerce" {
		t.Errorf("ListingType = %q, want %q", l.ListingType, "Ecommerce")
	}
	if l.AskingPrice == nil || *l.AskingPrice != 519000 {
		t.Errorf("AskingPrice = %v, want 519000", l.AskingPrice)
	}
	if l.Profit == nil || *l.Profit != 14112 {
		t.Errorf("Profit = %v, want 14112", l.Profit)
	}

	// Check raw content was stored
	if l.RawContent == nil {
		t.Fatal("RawContent is nil")
	}
	if l.RawContent["category"] != "Home and Garden" {
		t.Errorf("RawContent[category] = %v, want %q", l.RawContent["category"], "Home and Garden")
	}
}

func TestExtractListings_NoState(t *testing.T) {
	html := []byte(`<html><body><p>No state here</p></body></html>`)
	_, err := extractListings(html)
	if err == nil {
		t.Fatal("expected error when STATE not found, got nil")
	}
}

func TestParseCommaNumber(t *testing.T) {
	tests := []struct {
		input string
		want  *float64
	}{
		{"14,112", ptr(14112)},
		{"2,500", ptr(2500)},
		{"100", ptr(100)},
		{"", nil},
		{"-", nil},
		{"N/A", nil},
	}

	for _, tc := range tests {
		got := parseCommaNumber(tc.input)
		if tc.want == nil {
			if got != nil {
				t.Errorf("parseCommaNumber(%q) = %v, want nil", tc.input, *got)
			}
		} else if got == nil {
			t.Errorf("parseCommaNumber(%q) = nil, want %v", tc.input, *tc.want)
		} else if *got != *tc.want {
			t.Errorf("parseCommaNumber(%q) = %v, want %v", tc.input, *got, *tc.want)
		}
	}
}

func ptr(f float64) *float64 { return &f }
