package api

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/shafqat-a/Investolyze/backend/internal/api/handlers"
	"github.com/shafqat-a/Investolyze/backend/internal/scraper"
)

func NewRouter(pg *pgxpool.Pool, mongoDB *mongo.Database, engine *scraper.Engine) *gin.Engine {
	r := gin.Default()

	h := handlers.New(pg, mongoDB, engine)

	r.GET("/healthz", h.Health)

	api := r.Group("/api")
	{
		api.GET("/providers", h.ListProviders)
		api.POST("/providers", h.CreateProvider)
		api.GET("/providers/:id", h.GetProvider)
		api.PUT("/providers/:id", h.UpdateProvider)
		api.DELETE("/providers/:id", h.DeleteProvider)
		api.POST("/providers/:id/scrape", h.TriggerScrape)

		api.GET("/listings", h.ListListings)
		api.GET("/listings/:id", h.GetListing)
	}

	return r
}
