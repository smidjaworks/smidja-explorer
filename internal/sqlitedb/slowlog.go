package sqlitedb

import (
	"context"
	"os"
	"strconv"
	"time"

	"github.com/uptrace/bun"
)

// SlowQueryEnv names the environment variable that turns on the log of
// slow queries, for finding what is slow on a large library: a number of
// milliseconds, and every query that took longer is logged with its time
// and its SQL. Unset, nothing is added to the queries.
const SlowQueryEnv = "REFLIB_SLOW_QUERY_MS"

// slowLog logs the queries that took longer than its limit.
type slowLog struct{ limit time.Duration }

func (h slowLog) BeforeQuery(ctx context.Context, _ *bun.QueryEvent) context.Context { return ctx }

func (h slowLog) AfterQuery(_ context.Context, e *bun.QueryEvent) {
	if took := time.Since(e.StartTime); took >= h.limit {
		logger.Warn("slow query", "took", took.Round(time.Microsecond), "sql", e.Query)
	}
}

// withSlowLog is db with the log of slow queries when SlowQueryEnv says to.
func withSlowLog(db *bun.DB) *bun.DB {
	ms, err := strconv.Atoi(os.Getenv(SlowQueryEnv))
	if err != nil || ms < 0 {
		return db
	}
	return db.WithQueryHook(slowLog{limit: time.Duration(ms) * time.Millisecond})
}
