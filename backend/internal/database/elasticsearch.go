package database

import (
    "os"

    "github.com/elastic/go-elasticsearch/v8"
)

func NewElasticsearchClient() (*elasticsearch.Client, error) {
    cfg := elasticsearch.Config{
        Addresses: []string{
            getEnv("ELASTICSEARCH_URL", "http://localhost:9200"),
        },
        Username: getEnv("ELASTICSEARCH_USER", ""),
        Password: getEnv("ELASTICSEARCH_PASSWORD", ""),
    }

    return elasticsearch.NewClient(cfg)
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}