package proxy

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sup25/scrubix/internal/provider"
)

// func (h *Handler) GetDashboardData(c *gin.Context) {
// 	teamIDStr := c.GetString("team_id")

// 	stats, err := h.auditRepo.GetDashboardStats(c.Request.Context(), teamIDStr)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch dashboard statistics: " + err.Error()})
// 		return
// 	}

// 	// pgtype.Numeric → float64
// 	var totalCost float64
// 	if stats.TotalCost.Valid {
// 		f, _ := stats.TotalCost.Float64Value()
// 		totalCost = f.Float64
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"total_requests": stats.TotalRequests,
// 		"pii_detected":   stats.PiiDetected,
// 		"total_cost":     totalCost,
// 		"tokens_used":    stats.TotalTokens,
// 	})
// }

func (h *Handler) GetDashboardData(c *gin.Context) {
	teamIDStr := c.GetString("team_id")
	ctx := c.Request.Context()

	stats, err := h.auditRepo.GetDashboardStats(ctx, teamIDStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch dashboard statistics: " + err.Error()})
		return
	}

	recentLogs, err := h.auditRepo.GetRecentLogs(ctx, teamIDStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch recent logs: " + err.Error()})
		return
	}

	var totalCost float64
	if stats.TotalCost.Valid {
		f, _ := stats.TotalCost.Float64Value()
		totalCost = f.Float64
	}

	type recentLog struct {
		ID          string    `json:"id"`
		Model       string    `json:"model"`
		Provider    string    `json:"provider"`
		PiiDetected bool      `json:"pii_detected"`
		CostUSD     float64   `json:"cost_usd"`
		CreatedAt   time.Time `json:"created_at"`
	}

	logs := make([]recentLog, 0, len(recentLogs))
	for _, row := range recentLogs {
		var cost float64
		if row.CostUsd.Valid {
			f, _ := row.CostUsd.Float64Value()
			cost = f.Float64
		}
		logs = append(logs, recentLog{
			ID:          row.ID.String(),
			Model:       row.Model,
			Provider:    row.Provider,
			PiiDetected: row.PiiDetected,
			CostUSD:     cost,
			CreatedAt:   row.CreatedAt.Time,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"total_requests": stats.TotalRequests,
		"pii_detected":   stats.PiiDetected,
		"total_cost":     totalCost,
		"tokens_used":    stats.TotalTokens,
		"recent_logs":    logs,
	})
}

func (h *Handler) GetAuditLogs(c *gin.Context) {
	teamID := c.GetString("team_id")

	logs, err := h.auditRepo.GetAuditLogs(c.Request.Context(), teamID, 50)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"logs": logs})
}

func (h *Handler) GetRedactionHistory(c *gin.Context) {
	teamID := c.GetString("team_id")

	events, err := h.auditRepo.GetRedactionHistory(c.Request.Context(), teamID, 100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"events": events})
}

func (h *Handler) GetModels(c *gin.Context) {
	c.JSON(http.StatusOK, provider.SupportedModels())
}
