package controllers

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"go_flight/models"
)

type resonanceTrendPoint struct {
	Time  string `json:"time"`
	Count int64  `json:"count"`
}

type resonanceStats struct {
	LastHourCount int64                 `json:"last_hour_count"`
	YesterdayTotal int64                `json:"yesterday_total"`
	Trend          []resonanceTrendPoint `json:"trend"`
	Debug          map[string]interface{} `json:"debug,omitempty"`
}

var (
	resonanceStatsMu    sync.Mutex
	resonanceStatsCache resonanceStats
	resonanceStatsAt    time.Time
)

const resonanceStatsTTL = 10 * time.Second

// GetResonanceStats handles GET /api/resonance/stats.
func GetResonanceStats(c *gin.Context) {
	now := time.Now()
	debug := c.Query("debug") == "1"

	resonanceStatsMu.Lock()
	if !resonanceStatsAt.IsZero() && now.Sub(resonanceStatsAt) < resonanceStatsTTL {
		data := resonanceStatsCache
		resonanceStatsMu.Unlock()
		if debug {
			data.Debug = buildResonanceDebug(now)
		}
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"msg":  "success",
			"data": data,
		})
		return
	}
	resonanceStatsMu.Unlock()

	data := calculateResonanceStats(now)
	if debug {
		data.Debug = buildResonanceDebug(now)
	}

	resonanceStatsMu.Lock()
	resonanceStatsCache = data
	resonanceStatsAt = now
	resonanceStatsMu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": data,
	})
}

func calculateResonanceStats(now time.Time) resonanceStats {
	nowMs := now.UnixMilli()

	// 过去3小时
	var lastHourCount int64
	lastHourMs := now.Add(-3 * time.Hour).UnixMilli()
	_ = models.DB.Model(&models.LogEntry{}).
		Where("start_time >= ?", lastHourMs).
		Count(&lastHourCount).Error

	// 昨日总数（本地时间）
	yesterdayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -1)
	yesterdayEnd := yesterdayStart.Add(24 * time.Hour)
	var yesterdayTotal int64
	_ = models.DB.Model(&models.LogEntry{}).
		Where("start_time >= ? AND start_time < ?", yesterdayStart.UnixMilli(), yesterdayEnd.UnixMilli()).
		Count(&yesterdayTotal).Error

	// 趋势：最近12个整点（含当前小时）
	trendHours := 12
	trendStart := now.Truncate(time.Hour).Add(-time.Duration(trendHours-1) * time.Hour)
	trendStartMs := trendStart.UnixMilli()

	type bucketRow struct {
		Bucket int64
		Count  int64
	}
	var buckets []bucketRow
	_ = models.DB.Raw(
		`SELECT (start_time / 3600000) AS bucket, COUNT(*) AS count
		 FROM log_entries
		 WHERE start_time >= ? AND start_time <= ?
		 GROUP BY bucket`,
		trendStartMs, nowMs,
	).Scan(&buckets).Error

	bucketMap := make(map[int64]int64, len(buckets))
	for _, row := range buckets {
		bucketMap[row.Bucket] = row.Count
	}

	trend := make([]resonanceTrendPoint, 0, trendHours)
	for i := 0; i < trendHours; i++ {
		pointTime := trendStart.Add(time.Duration(i) * time.Hour)
		bucket := pointTime.UnixMilli() / 3600000
		trend = append(trend, resonanceTrendPoint{
			Time:  pointTime.Format("15:04"),
			Count: bucketMap[bucket],
		})
	}

	return resonanceStats{
		LastHourCount:  lastHourCount,
		YesterdayTotal: yesterdayTotal,
		Trend:          trend,
	}
}

func buildResonanceDebug(now time.Time) map[string]interface{} {
	debug := map[string]interface{}{}

	lastHourStart := now.Add(-3 * time.Hour)
	yesterdayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -1)
	yesterdayEnd := yesterdayStart.Add(24 * time.Hour)

	var minStartTime int64
	var maxStartTime int64
	var totalCount int64

	_ = models.DB.Model(&models.LogEntry{}).Select("MIN(start_time)").Scan(&minStartTime).Error
	_ = models.DB.Model(&models.LogEntry{}).Select("MAX(start_time)").Scan(&maxStartTime).Error
	_ = models.DB.Model(&models.LogEntry{}).Count(&totalCount).Error

	debug["server_time"] = now.Format("2006-01-02 15:04:05")
	debug["server_tz"] = now.Location().String()
	debug["last_hour_start_ms"] = lastHourStart.UnixMilli()
	debug["last_hour_end_ms"] = now.UnixMilli()
	debug["yesterday_start_ms"] = yesterdayStart.UnixMilli()
	debug["yesterday_end_ms"] = yesterdayEnd.UnixMilli()
	debug["min_start_time_ms"] = minStartTime
	debug["max_start_time_ms"] = maxStartTime
	debug["total_logs"] = totalCount

	return debug
}
