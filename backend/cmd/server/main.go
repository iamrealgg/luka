package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
    "github.com/luka/search-engine/internal/api/routes"
    "github.com/luka/search-engine/internal/cache"
    "github.com/luka/search-engine/internal/database"
    "github.com/luka/search-engine/internal/search/engine"
    "go.uber.org/zap"
)

func main() {
    // Charger les variables d'environnement
    if err := godotenv.Load(); err != nil {
        log.Println("Aucun fichier .env trouvé")
    }

    // Initialiser le logger
    logger, _ := zap.NewProduction()
    defer logger.Sync()

    // Initialiser Redis Cache
    redisClient := cache.NewRedisClient()
    defer redisClient.Close()

    // Initialiser Elasticsearch
    esClient, err := database.NewElasticsearchClient()
    if err != nil {
        logger.Fatal("Erreur de connexion à Elasticsearch", zap.Error(err))
    }

    // Initialiser le moteur de recherche
    searchEngine := engine.NewSearchEngine(esClient, redisClient, logger)

    // Configuration Gin
    if os.Getenv("ENV") == "production" {
        gin.SetMode(gin.ReleaseMode)
    }

    router := gin.New()
    
    // Configurer les routes
    routes.SetupRoutes(router, searchEngine, logger)

    // Configuration du serveur
    srv := &http.Server{
        Addr:           ":" + getEnv("PORT", "8080"),
        Handler:        router,
        ReadTimeout:    10 * time.Second,
        WriteTimeout:   10 * time.Second,
        MaxHeaderBytes: 1 << 20, // 1 MB
    }

    // Démarrage du serveur dans une goroutine
    go func() {
        logger.Info("Démarrage du serveur LUKA", zap.String("port", srv.Addr))
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            logger.Fatal("Erreur de démarrage du serveur", zap.Error(err))
        }
    }()

    // Arrêt gracieux
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    logger.Info("Arrêt du serveur...")

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if err := srv.Shutdown(ctx); err != nil {
        logger.Fatal("Erreur lors de l'arrêt du serveur", zap.Error(err))
    }

    logger.Info("Serveur arrêté")
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}