package perfmetrics

import (
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/perf_metrics_setting"
)

type channelSLABucketKey struct {
	channelId int
	bucketTs  int64
}

type channelSLAAtomicBucket struct {
	req     atomic.Int64
	ok      atomic.Int64
	rl429   atomic.Int64
	err5xx  atomic.Int64
	latMs   atomic.Int64
	ttftMs  atomic.Int64
	ttftCnt atomic.Int64
	outTok  atomic.Int64
	genMs   atomic.Int64
}

var hotChannelSLABuckets sync.Map

func recordChannelSLASample(channelId int, success bool, statusCode int, latencyMs int64, ttftMs int64, hasTtft bool, outputTokens int64, generationMs int64) {
	if channelId <= 0 {
		return
	}
	nowUnix := time.Now().Unix()
	hourBucket := nowUnix - (nowUnix % 3600)
	key := channelSLABucketKey{channelId: channelId, bucketTs: hourBucket}
	val, _ := hotChannelSLABuckets.LoadOrStore(key, &channelSLAAtomicBucket{})
	b := val.(*channelSLAAtomicBucket)
	b.req.Add(1)
	if success {
		b.ok.Add(1)
	} else if statusCode == 429 {
		b.rl429.Add(1)
	} else if statusCode >= 500 {
		b.err5xx.Add(1)
	}
	if latencyMs > 0 {
		b.latMs.Add(latencyMs)
	}
	if hasTtft && ttftMs >= 0 {
		b.ttftMs.Add(ttftMs)
		b.ttftCnt.Add(1)
	}
	if outputTokens > 0 {
		b.outTok.Add(outputTokens)
	}
	if generationMs > 0 {
		b.genMs.Add(generationMs)
	}
}

func flushLoop() {
	for {
		interval := perf_metrics_setting.GetFlushIntervalMinutes()
		time.Sleep(time.Duration(interval) * time.Minute)
		setting := perf_metrics_setting.GetSetting()
		if !setting.Enabled {
			continue
		}
		flushCompletedBuckets()
		flushChannelSLABuckets()
		cleanupExpiredMetrics(setting.RetentionDays)
	}
}

func flushCompletedBuckets() {
	currentBucket := bucketStart(time.Now().Unix())
	hotBuckets.Range(func(key, value any) bool {
		k := key.(bucketKey)
		if k.bucketTs >= currentBucket {
			return true
		}

		bucket := value.(*atomicBucket)
		drained := bucket.drain()
		if drained.requestCount == 0 {
			deleteOldEmptyBucket(k, key)
			return true
		}

		err := model.UpsertPerfMetric(&model.PerfMetric{
			ModelName:      k.model,
			Group:          k.group,
			BucketTs:       k.bucketTs,
			RequestCount:   drained.requestCount,
			SuccessCount:   drained.successCount,
			TotalLatencyMs: drained.totalLatencyMs,
			TtftSumMs:      drained.ttftSumMs,
			TtftCount:      drained.ttftCount,
			OutputTokens:   drained.outputTokens,
			GenerationMs:   drained.generationMs,
		})
		if err != nil {
			bucket.addCounters(drained)
			common.SysError(common.LogText("failed to flush perf metric bucket model=%s group=%s bucket=%d: %s", k.model, k.group, k.bucketTs, err.Error()))
			return true
		}

		deleteOldEmptyBucket(k, key)
		return true
	})
}

func deleteOldEmptyBucket(k bucketKey, rawKey any) {
	if k.bucketTs < bucketStart(time.Now().Add(-24*time.Hour).Unix()) {
		hotBuckets.Delete(rawKey)
	}
}

func cleanupExpiredMetrics(retentionDays int) {
	if retentionDays <= 0 {
		return
	}
	cutoff := time.Now().Add(-time.Duration(retentionDays) * 24 * time.Hour).Unix()
	if err := model.DeletePerfMetricsBefore(cutoff); err != nil {
		common.SysError(common.LogText("failed to cleanup expired perf metrics: %s", err.Error()))
	}
	if err := model.DeleteChannelSLAMetricsBefore(cutoff); err != nil {
		common.SysError(common.LogText("failed to cleanup expired channel SLA metrics: %s", err.Error()))
	}
}

func flushChannelSLABuckets() {
	hotChannelSLABuckets.Range(func(rawKey, rawVal any) bool {
		k := rawKey.(channelSLABucketKey)
		b := rawVal.(*channelSLAAtomicBucket)
		req := b.req.Swap(0)
		if req == 0 {
			if k.bucketTs < time.Now().Add(-2*time.Hour).Unix() {
				hotChannelSLABuckets.Delete(rawKey)
			}
			return true
		}
		metric := &model.ChannelSLAMetric{
			ChannelId:         k.channelId,
			BucketTs:          k.bucketTs,
			RequestCount:      req,
			SuccessCount:      b.ok.Swap(0),
			RateLimit429Count: b.rl429.Swap(0),
			Error5xxCount:     b.err5xx.Swap(0),
			TotalLatencyMs:    b.latMs.Swap(0),
			TtftSumMs:         b.ttftMs.Swap(0),
			TtftCount:         b.ttftCnt.Swap(0),
			OutputTokens:      b.outTok.Swap(0),
			GenerationMs:      b.genMs.Swap(0),
		}
		if err := model.UpsertChannelSLAMetric(metric); err != nil {
			b.req.Add(metric.RequestCount)
			b.ok.Add(metric.SuccessCount)
			b.rl429.Add(metric.RateLimit429Count)
			b.err5xx.Add(metric.Error5xxCount)
			b.latMs.Add(metric.TotalLatencyMs)
			b.ttftMs.Add(metric.TtftSumMs)
			b.ttftCnt.Add(metric.TtftCount)
			b.outTok.Add(metric.OutputTokens)
			b.genMs.Add(metric.GenerationMs)
			common.SysError(common.LogText("failed to flush channel SLA metric channel=%d: %s", k.channelId, err.Error()))
		}
		return true
	})
}

func redisCounters(values map[string]string) counters {
	return counters{
		requestCount:   parseRedisInt(values["req"]),
		successCount:   parseRedisInt(values["ok"]),
		totalLatencyMs: parseRedisInt(values["lat"]),
		ttftSumMs:      parseRedisInt(values["ttft"]),
		ttftCount:      parseRedisInt(values["ttft_n"]),
		outputTokens:   parseRedisInt(values["out"]),
		generationMs:   parseRedisInt(values["gen_ms"]),
	}
}

func parseRedisInt(value string) int64 {
	if value == "" {
		return 0
	}
	parsed, _ := strconv.ParseInt(value, 10, 64)
	return parsed
}
