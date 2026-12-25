package controller

import (
	"crypto/subtle"
	"net/http"
	"os"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/prommetrics"
	"github.com/gin-gonic/gin"
)

// GetPrometheusMetrics exposes /api/metrics in Prometheus exposition format.
// Access is authorized via METRICS_BEARER_TOKEN (for Prometheus scrapers).
func GetPrometheusMetrics(c *gin.Context) {
	expectedToken := strings.TrimSpace(os.Getenv("METRICS_BEARER_TOKEN"))
	if expectedToken == "" {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": "Prometheus metrics endpoint requires METRICS_BEARER_TOKEN environment variable to be configured",
		})
		return
	}
	authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
	provided, ok := strings.CutPrefix(authHeader, "Bearer ")
	if !ok {
		provided, ok = strings.CutPrefix(authHeader, "bearer ")
	}
	provided = strings.TrimSpace(provided)
	if !ok || subtle.ConstantTimeCompare([]byte(provided), []byte(expectedToken)) != 1 {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	prommetrics.Handler().ServeHTTP(c.Writer, c.Request)
}

func GetAdminChannelSLASummary(c *gin.Context) {
	startTs, endTs := parseRevenueTimeWindow(c)
	rows, err := model.GetChannelSLASummaries(startTs, endTs)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, rows)
}
