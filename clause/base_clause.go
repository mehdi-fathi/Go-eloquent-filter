package clause

import (
	"context"
	"log/slog"
	"time"

	"github.com/mehdi-fathi/eloquent-filter/model"
)

// Handler applies a custom detected condition to a query.
type Handler func(query *model.Query, field string, values any, m *model.FilterModel) *model.Query

// Host supplies logging settings and custom clause handlers.
type Host interface {
	LookupClause(token string) Handler
	MaxLimit() int
	CustomMethodSign() string
	FuzzyVariations() map[string][]string
	KeepQueryLog() bool
	MaxTimeQuery() *float64
	LogType() string
}

// BaseClause is the shared handle and log path for filter clauses.
// Child clauses supply apply. PHP BaseClause is abstract for that reason.
type BaseClause struct {
	host   Host
	Values any
	Filter string
}

// NewBaseClause builds a clause bound to the given host settings.
func NewBaseClause(host Host, values any, filter string) *BaseClause {
	return &BaseClause{host: host, Values: values, Filter: filter}
}

// Handle runs the rest of the pipeline, then this clause, then optional logging.
// PHP: BaseClause::handle lines 28-39.
func (c *BaseClause) Handle(ctx context.Context, query *model.Query, next func(*model.Query) *model.Query, apply func(*model.Query) *model.Query) *model.Query {
	if next != nil {
		query = next(query)
	}

	start := time.Now()
	out := query
	if apply != nil {
		out = apply(query)
	}
	c.RecordLog(ctx, out, start)
	return out
}

// RecordLog writes the query log when config asks for it.
// PHP: BaseClause::recordLog lines 53-74.
func (c *BaseClause) RecordLog(ctx context.Context, query *model.Query, start time.Time) {
	if c.host == nil || !c.host.KeepQueryLog() {
		return
	}

	executionTime := time.Since(start).Seconds()
	maxTime := c.host.MaxTimeQuery()
	if maxTime != nil && *maxTime != 0 {
		if executionTime < *maxTime {
			return
		}
	}

	c.createLog(ctx, query, executionTime)
}

func (c *BaseClause) createLog(ctx context.Context, query *model.Query, executionTime float64) {
	sql := ""
	var bindings []any
	if query != nil {
		sql = query.SQL
		bindings = query.Bindings
		if query.DB != nil {
			if got, args, err := query.DB.ToSQL(ctx); err == nil {
				sql = got
				bindings = args
				query.SQL = got
				query.Bindings = args
			}
		}
	}

	slog.InfoContext(ctx, "eloquentFilter query",
		"query", sql,
		"binding", bindings,
		"time", executionTime,
		"type", c.host.LogType(),
	)
}
