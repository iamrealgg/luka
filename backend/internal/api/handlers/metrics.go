package handlers

import (
    "github.com/gin-gonic/gin"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
    searchDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "luka_search_duration_seconds",
            Help: "Durée des recherches",
        },
        []string{"status"},
    )

    searchTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "luka_search_total",
            Help: "Nombre total de recherches",
        },
        []string{"status"},
    )
)

func init() {
    prometheus.MustRegister(searchDuration)
    prometheus.MustRegister(searchTotal)
}

func PrometheusHandler() gin.HandlerFunc {
    h := promhttp.Handler()
    return func(c *gin.Context) {
        h.ServeHTTP(c.Writer, c.Request)
    }
}