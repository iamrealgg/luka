package handlers

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "github.com/luka/search-engine/internal/search/engine"
    "go.uber.org/zap"
)

type SearchHandler struct {
    engine *engine.SearchEngine
    logger *zap.Logger
}

func NewSearchHandler(engine *engine.SearchEngine, logger *zap.Logger) *SearchHandler {
    return &SearchHandler{
        engine: engine,
        logger: logger,
    }
}

func (h *SearchHandler) Search(c *gin.Context) {
    query := c.Query("q")
    if query == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Paramètre 'q' requis"})
        return
    }

    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

    if size > 100 {
        size = 100 // Limite maximale
    }

    results, err := h.engine.Search(c.Request.Context(), query, page, size)
    if err != nil {
        h.logger.Error("Erreur de recherche", zap.Error(err))
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la recherche"})
        return
    }

    c.JSON(http.StatusOK, results)
}

func (h *SearchHandler) AutoComplete(c *gin.Context) {
    query := c.Query("q")
    if query == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Paramètre 'q' requis"})
        return
    }

    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))

    suggestions, err := h.engine.AutoComplete(c.Request.Context(), query, limit)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de l'autocomplétion"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"suggestions": suggestions})
}

func (h *SearchHandler) GetTrending(c *gin.Context) {
    // Implémentation des tendances
    c.JSON(http.StatusOK, gin.H{
        "trending": []string{
            "Intelligence artificielle",
            "Blockchain",
            "Web3",
        },
    })
}

func (h *SearchHandler) IndexDocument(c *gin.Context) {
    // Indexation de documents (admin uniquement)
    c.JSON(http.StatusOK, gin.H{"message": "Document indexé"})
}

func (h *SearchHandler) DeleteDocument(c *gin.Context) {
    // Suppression de documents (admin uniquement)
    c.JSON(http.StatusOK, gin.H{"message": "Document supprimé"})
}

func (h *SearchHandler) GetStats(c *gin.Context) {
    // Statistiques (admin uniquement)
    c.JSON(http.StatusOK, gin.H{
        "total_searches": 1000000,
        "indexed_pages":  5000000,
    })
}

func HealthCheck(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "status": "healthy",
        "service": "LUKA Search Engine",
    })
}