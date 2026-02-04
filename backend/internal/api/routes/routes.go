package routes

import (
    "github.com/gin-gonic/gin"
    "github.com/luka/search-engine/internal/api/handlers"
    "github.com/luka/search-engine/internal/api/middleware"
    "github.com/luka/search-engine/internal/search/engine"
    "go.uber.org/zap"
)

func SetupRoutes(router *gin.Engine, searchEngine *engine.SearchEngine, logger *zap.Logger) {
    // Middleware globaux
    router.Use(middleware.CORS())
    router.Use(middleware.SecurityHeaders())
    router.Use(middleware.RateLimiter())
    router.Use(middleware.Logger(logger))
    router.Use(middleware.Recovery(logger))
    router.Use(middleware.RequestID())

    // Handler
    searchHandler := handlers.NewSearchHandler(searchEngine, logger)

    // Routes publiques
    api := router.Group("/api/v1")
    {
        // Health check
        api.GET("/health", handlers.HealthCheck)
        
        // Recherche
        api.GET("/search", searchHandler.Search)
        api.GET("/suggest", searchHandler.AutoComplete)
        
        // Trending
        api.GET("/trending", searchHandler.GetTrending)
    }

    // Routes protégées (admin)
    admin := router.Group("/api/v1/admin")
    admin.Use(middleware.AuthMiddleware())
    {
        admin.POST("/index", searchHandler.IndexDocument)
        admin.DELETE("/index/:id", searchHandler.DeleteDocument)
        admin.GET("/stats", searchHandler.GetStats)
    }
}