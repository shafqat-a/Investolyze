-- name: ListListings :many
SELECT * FROM listings ORDER BY scraped_at DESC LIMIT $1 OFFSET $2;

-- name: GetListing :one
SELECT * FROM listings WHERE id = $1;

-- name: CountListings :one
SELECT count(*) FROM listings;

-- name: ListListingsByProvider :many
SELECT * FROM listings WHERE provider_id = $1 ORDER BY scraped_at DESC LIMIT $2 OFFSET $3;
