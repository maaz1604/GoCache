package metrics

import (
	"sync/atomic"
	"time"
)

// Metrics collects cache operation statistics
type Metrics struct {
	// Operation counts
	totalGets    uint64
	totalSets    uint64
	totalDeletes uint64

	// Cache performance
	cacheHits   uint64
	cacheMisses uint64

	// Latency tracking (in nanoseconds)
	totalGetLatency    uint64
	totalSetLatency    uint64
	totalDeleteLatency uint64

	// Errors
	totalErrors uint64

	// Start time for uptime calculation
	startTime time.Time
}

// New creates a new Metrics instance
func New() *Metrics {
	return &Metrics{
		startTime: time.Now(),
	}
}

// RecordGet records a get operation
func (m *Metrics) RecordGet(hit bool, latency time.Duration) {
	atomic.AddUint64(&m.totalGets, 1)
	atomic.AddUint64(&m.totalGetLatency, uint64(latency.Nanoseconds()))
	if hit {
		atomic.AddUint64(&m.cacheHits, 1)
	} else {
		atomic.AddUint64(&m.cacheMisses, 1)
	}
}

// RecordSet records a set operation
func (m *Metrics) RecordSet(latency time.Duration) {
	atomic.AddUint64(&m.totalSets, 1)
	atomic.AddUint64(&m.totalSetLatency, uint64(latency.Nanoseconds()))
}

// RecordDelete records a delete operation
func (m *Metrics) RecordDelete(latency time.Duration) {
	atomic.AddUint64(&m.totalDeletes, 1)
	atomic.AddUint64(&m.totalDeleteLatency, uint64(latency.Nanoseconds()))
}

// RecordError records an error
func (m *Metrics) RecordError() {
	atomic.AddUint64(&m.totalErrors, 1)
}

// Stats represents a snapshot of metrics
type Stats struct {
	TotalGets     uint64        `json:"total_gets"`
	TotalSets     uint64        `json:"total_sets"`
	TotalDeletes  uint64        `json:"total_deletes"`
	CacheHits     uint64        `json:"cache_hits"`
	CacheMisses   uint64        `json:"cache_misses"`
	HitRate       float64       `json:"hit_rate"`
	AvgGetLatency time.Duration `json:"avg_get_latency"`
	AvgSetLatency time.Duration `json:"avg_set_latency"`
	TotalErrors   uint64        `json:"total_errors"`
	Uptime        time.Duration `json:"uptime"`
}

// GetStats returns a snapshot of current metrics
func (m *Metrics) GetStats() Stats {
	gets := atomic.LoadUint64(&m.totalGets)
	sets := atomic.LoadUint64(&m.totalSets)
	deletes := atomic.LoadUint64(&m.totalDeletes)
	hits := atomic.LoadUint64(&m.cacheHits)
	misses := atomic.LoadUint64(&m.cacheMisses)
	getLatency := atomic.LoadUint64(&m.totalGetLatency)
	setLatency := atomic.LoadUint64(&m.totalSetLatency)
	errors := atomic.LoadUint64(&m.totalErrors)

	var hitRate float64
	if gets > 0 {
		hitRate = float64(hits) / float64(gets) * 100
	}

	var avgGetLatency, avgSetLatency time.Duration
	if gets > 0 {
		avgGetLatency = time.Duration(getLatency / gets)
	}
	if sets > 0 {
		avgSetLatency = time.Duration(setLatency / sets)
	}

	return Stats{
		TotalGets:     gets,
		TotalSets:     sets,
		TotalDeletes:  deletes,
		CacheHits:     hits,
		CacheMisses:   misses,
		HitRate:       hitRate,
		AvgGetLatency: avgGetLatency,
		AvgSetLatency: avgSetLatency,
		TotalErrors:   errors,
		Uptime:        time.Since(m.startTime),
	}
}

// Reset clears all metrics
func (m *Metrics) Reset() {
	atomic.StoreUint64(&m.totalGets, 0)
	atomic.StoreUint64(&m.totalSets, 0)
	atomic.StoreUint64(&m.totalDeletes, 0)
	atomic.StoreUint64(&m.cacheHits, 0)
	atomic.StoreUint64(&m.cacheMisses, 0)
	atomic.StoreUint64(&m.totalGetLatency, 0)
	atomic.StoreUint64(&m.totalSetLatency, 0)
	atomic.StoreUint64(&m.totalDeleteLatency, 0)
	atomic.StoreUint64(&m.totalErrors, 0)
	m.startTime = time.Now()
}

// PrometheusFormat returns metrics in Prometheus exposition format
func (m *Metrics) PrometheusFormat() string {
	stats := m.GetStats()
	return `# HELP gocache_gets_total Total number of GET operations
# TYPE gocache_gets_total counter
gocache_gets_total ` + formatUint(stats.TotalGets) + `
# HELP gocache_sets_total Total number of SET operations
# TYPE gocache_sets_total counter
gocache_sets_total ` + formatUint(stats.TotalSets) + `
# HELP gocache_deletes_total Total number of DELETE operations
# TYPE gocache_deletes_total counter
gocache_deletes_total ` + formatUint(stats.TotalDeletes) + `
# HELP gocache_cache_hits_total Total number of cache hits
# TYPE gocache_cache_hits_total counter
gocache_cache_hits_total ` + formatUint(stats.CacheHits) + `
# HELP gocache_cache_misses_total Total number of cache misses
# TYPE gocache_cache_misses_total counter
gocache_cache_misses_total ` + formatUint(stats.CacheMisses) + `
# HELP gocache_errors_total Total number of errors
# TYPE gocache_errors_total counter
gocache_errors_total ` + formatUint(stats.TotalErrors) + `
`
}

func formatUint(n uint64) string {
	if n == 0 {
		return "0"
	}
	// Simple uint to string conversion
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
