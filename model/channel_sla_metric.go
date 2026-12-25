package model

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ChannelSLAMetric stores hourly aggregated upstream provider health & SLA
// telemetry (success rate, 429 rate-limit ratio, 5xx errors, TTFT, TPS).
type ChannelSLAMetric struct {
	Id                int   `json:"id" gorm:"primaryKey"`
	ChannelId         int   `json:"channel_id" gorm:"uniqueIndex:idx_channel_sla_bucket,priority:1;index"`
	BucketTs          int64 `json:"bucket_ts" gorm:"uniqueIndex:idx_channel_sla_bucket,priority:2;index:idx_channel_sla_ts"`
	RequestCount      int64 `json:"request_count" gorm:"default:0"`
	SuccessCount      int64 `json:"success_count" gorm:"default:0"`
	RateLimit429Count int64 `json:"rate_limit_429_count" gorm:"default:0"`
	Error5xxCount     int64 `json:"error_5xx_count" gorm:"default:0"`
	TotalLatencyMs    int64 `json:"total_latency_ms" gorm:"default:0"`
	TtftSumMs         int64 `json:"ttft_sum_ms" gorm:"default:0"`
	TtftCount         int64 `json:"ttft_count" gorm:"default:0"`
	OutputTokens      int64 `json:"output_tokens" gorm:"default:0"`
	GenerationMs      int64 `json:"generation_ms" gorm:"default:0"`
}

func (ChannelSLAMetric) TableName() string {
	return "channel_sla_metrics"
}

func UpsertChannelSLAMetric(metric *ChannelSLAMetric) error {
	if metric == nil || metric.ChannelId <= 0 || metric.RequestCount == 0 {
		return nil
	}
	return DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "channel_id"},
			{Name: "bucket_ts"},
		},
		DoUpdates: clause.Assignments(map[string]any{
			"request_count":        gorm.Expr("channel_sla_metrics.request_count + ?", metric.RequestCount),
			"success_count":        gorm.Expr("channel_sla_metrics.success_count + ?", metric.SuccessCount),
			"rate_limit_429_count": gorm.Expr("channel_sla_metrics.rate_limit_429_count + ?", metric.RateLimit429Count),
			"error_5xx_count":      gorm.Expr("channel_sla_metrics.error_5xx_count + ?", metric.Error5xxCount),
			"total_latency_ms":     gorm.Expr("channel_sla_metrics.total_latency_ms + ?", metric.TotalLatencyMs),
			"ttft_sum_ms":          gorm.Expr("channel_sla_metrics.ttft_sum_ms + ?", metric.TtftSumMs),
			"ttft_count":           gorm.Expr("channel_sla_metrics.ttft_count + ?", metric.TtftCount),
			"output_tokens":        gorm.Expr("channel_sla_metrics.output_tokens + ?", metric.OutputTokens),
			"generation_ms":        gorm.Expr("channel_sla_metrics.generation_ms + ?", metric.GenerationMs),
		}),
	}).Create(metric).Error
}

type ChannelSLASummary struct {
	ChannelId         int     `json:"channel_id"`
	ChannelName       string  `json:"channel_name"`
	Status            int     `json:"status"`
	RequestCount      int64   `json:"request_count"`
	SuccessCount      int64   `json:"success_count"`
	RateLimit429Count int64   `json:"rate_limit_429_count"`
	Error5xxCount     int64   `json:"error_5xx_count"`
	SuccessRatePct    float64 `json:"success_rate_pct"`
	Rate429Pct        float64 `json:"rate_429_pct"`
	AvgLatencyMs      float64 `json:"avg_latency_ms"`
	AvgTtftMs         float64 `json:"avg_ttft_ms"`
	AvgTokensPerSec   float64 `json:"avg_tokens_per_sec"`
}

func GetChannelSLASummaries(startTs int64, endTs int64) ([]ChannelSLASummary, error) {
	var raw []struct {
		ChannelId         int   `gorm:"column:channel_id"`
		RequestCount      int64 `gorm:"column:request_count"`
		SuccessCount      int64 `gorm:"column:success_count"`
		RateLimit429Count int64 `gorm:"column:rate_limit_429_count"`
		Error5xxCount     int64 `gorm:"column:error_5xx_count"`
		TotalLatencyMs    int64 `gorm:"column:total_latency_ms"`
		TtftSumMs         int64 `gorm:"column:ttft_sum_ms"`
		TtftCount         int64 `gorm:"column:ttft_count"`
		OutputTokens      int64 `gorm:"column:output_tokens"`
		GenerationMs      int64 `gorm:"column:generation_ms"`
	}
	err := DB.Model(&ChannelSLAMetric{}).
		Select("channel_id, SUM(request_count) AS request_count, SUM(success_count) AS success_count, SUM(rate_limit_429_count) AS rate_limit_429_count, SUM(error_5xx_count) AS error_5xx_count, SUM(total_latency_ms) AS total_latency_ms, SUM(ttft_sum_ms) AS ttft_sum_ms, SUM(ttft_count) AS ttft_count, SUM(output_tokens) AS output_tokens, SUM(generation_ms) AS generation_ms").
		Where("bucket_ts >= ? AND bucket_ts <= ?", startTs, endTs).
		Group("channel_id").
		Having("SUM(request_count) > 0").
		Order("request_count DESC").
		Scan(&raw).Error
	if err != nil {
		return nil, err
	}

	var channels []Channel
	_ = DB.Select("id", "name", "status").Find(&channels).Error
	chMap := make(map[int]Channel, len(channels))
	for _, ch := range channels {
		chMap[ch.Id] = ch
	}

	res := make([]ChannelSLASummary, 0, len(raw))
	for _, r := range raw {
		ch := chMap[r.ChannelId]
		summary := ChannelSLASummary{
			ChannelId:         r.ChannelId,
			ChannelName:       ch.Name,
			Status:            ch.Status,
			RequestCount:      r.RequestCount,
			SuccessCount:      r.SuccessCount,
			RateLimit429Count: r.RateLimit429Count,
			Error5xxCount:     r.Error5xxCount,
		}
		if r.RequestCount > 0 {
			summary.SuccessRatePct = float64(r.SuccessCount) * 100.0 / float64(r.RequestCount)
			summary.Rate429Pct = float64(r.RateLimit429Count) * 100.0 / float64(r.RequestCount)
			summary.AvgLatencyMs = float64(r.TotalLatencyMs) / float64(r.RequestCount)
		}
		if r.TtftCount > 0 {
			summary.AvgTtftMs = float64(r.TtftSumMs) / float64(r.TtftCount)
		}
		if r.GenerationMs > 0 && r.OutputTokens > 0 {
			summary.AvgTokensPerSec = float64(r.OutputTokens) * 1000.0 / float64(r.GenerationMs)
		}
		res = append(res, summary)
	}
	return res, nil
}

func DeleteChannelSLAMetricsBefore(cutoffTs int64) error {
	if cutoffTs <= 0 {
		return nil
	}
	return DB.Where("bucket_ts < ?", cutoffTs).Delete(&ChannelSLAMetric{}).Error
}
