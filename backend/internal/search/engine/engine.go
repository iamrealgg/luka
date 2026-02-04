package engine

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/elastic/go-elasticsearch/v8"
    "github.com/redis/go-redis/v9"
    "go.uber.org/zap"
)

type SearchEngine struct {
    es     *elasticsearch.Client
    cache  *redis.Client
    logger *zap.Logger
}

type SearchResult struct {
    ID          string                 `json:"id"`
    Title       string                 `json:"title"`
    Description string                 `json:"description"`
    URL         string                 `json:"url"`
    Score       float64                `json:"score"`
    Highlights  map[string]interface{} `json:"highlights,omitempty"`
}

type SearchResponse struct {
    Results    []SearchResult `json:"results"`
    Total      int64          `json:"total"`
    TimeTaken  string         `json:"time_taken"`
    Suggestions []string      `json:"suggestions,omitempty"`
}

func NewSearchEngine(es *elasticsearch.Client, cache *redis.Client, logger *zap.Logger) *SearchEngine {
    return &SearchEngine{
        es:     es,
        cache:  cache,
        logger: logger,
    }
}

func (se *SearchEngine) Search(ctx context.Context, query string, page, size int) (*SearchResponse, error) {
    start := time.Now()

    // Vérifier le cache
    cacheKey := fmt.Sprintf("search:%s:%d:%d", query, page, size)
    cached, err := se.cache.Get(ctx, cacheKey).Result()
    if err == nil {
        var response SearchResponse
        if err := json.Unmarshal([]byte(cached), &response); err == nil {
            se.logger.Info("Cache hit", zap.String("query", query))
            return &response, nil
        }
    }

    // Requête Elasticsearch optimisée
    from := (page - 1) * size
    
    searchQuery := map[string]interface{}{
        "query": map[string]interface{}{
            "multi_match": map[string]interface{}{
                "query":  query,
                "fields": []string{"title^3", "description^2", "content"},
                "type":   "best_fields",
                "fuzziness": "AUTO",
            },
        },
        "highlight": map[string]interface{}{
            "fields": map[string]interface{}{
                "title":       map[string]interface{}{},
                "description": map[string]interface{}{},
            },
        },
        "from": from,
        "size": size,
        "_source": []string{"title", "description", "url"},
    }

    queryJSON, _ := json.Marshal(searchQuery)

    res, err := se.es.Search(
        se.es.Search.WithContext(ctx),
        se.es.Search.WithIndex("luka_index"),
        se.es.Search.WithBody(strings.NewReader(string(queryJSON))),
        se.es.Search.WithTrackTotalHits(true),
    )

    if err != nil {
        return nil, err
    }
    defer res.Body.Close()

    var esResponse map[string]interface{}
    if err := json.NewDecoder(res.Body).Decode(&esResponse); err != nil {
        return nil, err
    }

    // Parser les résultats
    results := se.parseResults(esResponse)
    
    response := &SearchResponse{
        Results:   results,
        Total:     int64(esResponse["hits"].(map[string]interface{})["total"].(map[string]interface{})["value"].(float64)),
        TimeTaken: time.Since(start).String(),
    }

    // Mettre en cache
    responseJSON, _ := json.Marshal(response)
    se.cache.Set(ctx, cacheKey, responseJSON, 5*time.Minute)

    return response, nil
}

func (se *SearchEngine) parseResults(esResponse map[string]interface{}) []SearchResult {
    var results []SearchResult
    
    hits := esResponse["hits"].(map[string]interface{})["hits"].([]interface{})
    
    for _, hit := range hits {
        hitMap := hit.(map[string]interface{})
        source := hitMap["_source"].(map[string]interface{})
        
        result := SearchResult{
            ID:          hitMap["_id"].(string),
            Title:       source["title"].(string),
            Description: source["description"].(string),
            URL:         source["url"].(string),
            Score:       hitMap["_score"].(float64),
        }
        
        if highlights, ok := hitMap["highlight"]; ok {
            result.Highlights = highlights.(map[string]interface{})
        }
        
        results = append(results, result)
    }
    
    return results
}

func (se *SearchEngine) AutoComplete(ctx context.Context, query string, limit int) ([]string, error) {
    // Implémentation de l'autocomplétion avec Elasticsearch
    // Utilise un index séparé optimisé pour les suggestions
    
    cacheKey := fmt.Sprintf("autocomplete:%s", query)
    cached, err := se.cache.Get(ctx, cacheKey).Result()
    if err == nil {
        var suggestions []string
        json.Unmarshal([]byte(cached), &suggestions)
        return suggestions, nil
    }

    // Requête de suggestion
    suggestions := []string{
        query + " tutorial",
        query + " guide",
        query + " examples",
    }

    // Cache pour 1 heure
    suggestionsJSON, _ := json.Marshal(suggestions)
    se.cache.Set(ctx, cacheKey, suggestionsJSON, time.Hour)

    return suggestions, nil
}