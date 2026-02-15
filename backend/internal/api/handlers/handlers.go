package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/shafqat-a/Investolyze/backend/internal/scraper"
	db "github.com/shafqat-a/Investolyze/backend/internal/store/postgres/db"
)

type Handler struct {
	queries *db.Queries
	mongoDB *mongo.Database
	engine  *scraper.Engine
}

func New(pg *pgxpool.Pool, mongoDB *mongo.Database, engine *scraper.Engine) *Handler {
	return &Handler{
		queries: db.New(pg),
		mongoDB: mongoDB,
		engine:  engine,
	}
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// --- Providers ---

func (h *Handler) ListProviders(c *gin.Context) {
	providers, err := h.queries.ListProviders(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"providers": providers})
}

type createProviderRequest struct {
	Name    string `json:"name" binding:"required"`
	Slug    string `json:"slug" binding:"required"`
	BaseURL string `json:"base_url" binding:"required"`
	Enabled bool   `json:"enabled"`
	Config  any    `json:"config"`
}

func (h *Handler) CreateProvider(c *gin.Context) {
	var req createProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	configBytes, _ := json.Marshal(req.Config)
	if req.Config == nil {
		configBytes = []byte("{}")
	}

	provider, err := h.queries.CreateProvider(c.Request.Context(), db.CreateProviderParams{
		Name:    req.Name,
		Slug:    req.Slug,
		BaseUrl: req.BaseURL,
		Enabled: req.Enabled,
		Config:  configBytes,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, provider)
}

func (h *Handler) GetProvider(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	provider, err := h.queries.GetProvider(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "provider not found"})
		return
	}
	c.JSON(http.StatusOK, provider)
}

type updateProviderRequest struct {
	Name    string `json:"name" binding:"required"`
	BaseURL string `json:"base_url" binding:"required"`
	Enabled bool   `json:"enabled"`
	Config  any    `json:"config"`
}

func (h *Handler) UpdateProvider(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req updateProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	configBytes, _ := json.Marshal(req.Config)
	if req.Config == nil {
		configBytes = []byte("{}")
	}

	provider, err := h.queries.UpdateProvider(c.Request.Context(), db.UpdateProviderParams{
		ID:      id,
		Name:    req.Name,
		BaseUrl: req.BaseURL,
		Enabled: req.Enabled,
		Config:  configBytes,
	})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "provider not found"})
		return
	}
	c.JSON(http.StatusOK, provider)
}

func (h *Handler) DeleteProvider(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.queries.DeleteProvider(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (h *Handler) TriggerScrape(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	provider, err := h.queries.GetProvider(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "provider not found"})
		return
	}

	count, err := h.engine.RunScrape(c.Request.Context(), provider.ID, provider.Slug, string(provider.Config))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"scraped": count})
}

// --- Listings ---

func (h *Handler) ListListings(c *gin.Context) {
	limit, _ := strconv.ParseInt(c.DefaultQuery("limit", "50"), 10, 32)
	offset, _ := strconv.ParseInt(c.DefaultQuery("offset", "0"), 10, 32)

	listings, err := h.queries.ListListings(c.Request.Context(), db.ListListingsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	total, _ := h.queries.CountListings(c.Request.Context())

	c.JSON(http.StatusOK, gin.H{
		"listings": listings,
		"total":    total,
	})
}

func (h *Handler) GetListing(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	listing, err := h.queries.GetListing(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "listing not found"})
		return
	}

	// Fetch raw content from MongoDB
	var rawContent map[string]any
	coll := h.mongoDB.Collection("listing_content")
	result := coll.FindOne(c.Request.Context(), map[string]any{
		"provider_id": listing.ProviderID,
		"external_id": listing.ExternalID,
	})
	_ = result.Decode(&rawContent)

	c.JSON(http.StatusOK, gin.H{
		"listing":     listing,
		"raw_content": rawContent,
	})
}
