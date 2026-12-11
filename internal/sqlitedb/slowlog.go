package sqlitedb

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"reflib/internal/metrics"
)

// SlowQueryEnv names the environment variable that turns on the log of
// slow queries, for finding what is slow on a large library: a number of
// milliseconds, and every query that took longer is logged with its time
// and its SQL. Unset, nothing is logged; the metrics count a query as slow
// past it, or past DefaultSlow.
const SlowQueryEnv = "REFLIB_SLOW_QUERY_MS"

// DefaultSlow is when the metrics count a query as slow without SlowQueryEnv.
const DefaultSlow = 250 * time.Millisecond

// slowLog logs the queries that took longer than its limit.
type slowLog struct{ limit time.Duration }

func (h slowLog) BeforeQuery(ctx context.Context, _ *bun.QueryEvent) context.Context { return ctx }

func (h slowLog) AfterQuery(_ context.Context, e *bun.QueryEvent) {
	if took := time.Since(e.StartTime); took >= h.limit {
		logger.Warn("slow query", "took", took.Round(time.Microsecond), "sql", e.Query)
	}
}

// slowLimit is the limit SlowQueryEnv sets; false when it sets none.
func slowLimit() (time.Duration, bool) {
	ms, err := strconv.Atoi(os.Getenv(SlowQueryEnv))
	if err != nil || ms < 0 {
		return 0, false
	}
	return time.Duration(ms) * time.Millisecond, true
}

// withSlowLog is db with the log of slow queries when SlowQueryEnv says to.
func withSlowLog(db *bun.DB) *bun.DB {
	limit, ok := slowLimit()
	if !ok {
		return db
	}
	return db.WithQueryHook(slowLog{limit: limit})
}

// queryMetrics counts every query of one database into the metrics (ADR
// 0075): how long it took, and whether it was slow.
type queryMetrics struct {
	took  *metrics.Timing
	slow  *metrics.Counter
	limit time.Duration
}

func (h queryMetrics) BeforeQuery(ctx context.Context, _ *bun.QueryEvent) context.Context { return ctx }

func (h queryMetrics) AfterQuery(_ context.Context, e *bun.QueryEvent) {
	took := time.Since(e.StartTime)
	h.took.Observe(took)
	if took >= h.limit {
		h.slow.Add(1)
	}
}

// withMetrics is db with its queries counted under the store its file
// names: library, thumbs, vectors, textvectors.
func withMetrics(db *bun.DB, path string) *bun.DB {
	store := storeName(path)
	return db.WithQueryHook(queryMetrics{
		took: metrics.Default.Timing(metrics.StoreQuery, store),
		slow: metrics.Default.Counter(metrics.StoreSlow, store), limit: SlowLimit(),
	})
}

// SlowLimit is when the metrics count a query as slow: SlowQueryEnv's
// limit, or DefaultSlow without one.
func SlowLimit() time.Duration {
	if limit, ok := slowLimit(); ok {
		return limit
	}
	return DefaultSlow
}

// storeName is the label of a database file in the metrics: its name
// without .db, in lower case.
func storeName(path string) string {
	return strings.ToLower(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
}
