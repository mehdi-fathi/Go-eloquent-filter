package eloquentfilter_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"

	"github.com/mehdi-fathi/eloquent-filter"
)

func TestBaseClauseDoesNotLogByDefault(t *testing.T) {
	logs, client := newAppWithLogs(t, eloquentfilter.New())
	pkg := eloquentfilter.From(client.Context())
	clause := pkg.NewBaseClause("published", "status")

	clause.Handle(client.Context(), &eloquentfilter.Query{SQL: "select 1"}, identityQuery, identityQuery)

	if strings.Contains(logs.String(), "eloquentFilter query") {
		t.Fatalf("default config must not write a query log, got %q", logs.String())
	}
}

func TestBaseClauseLogsWhenKeepingQueryIsOn(t *testing.T) {
	logs, client := newAppWithLogs(t, eloquentfilter.New(func(cfg *eloquentfilter.Config) {
		cfg.Log.HasKeepingQuery = true
	}))
	pkg := eloquentfilter.From(client.Context())
	clause := pkg.NewBaseClause("published", "status")

	clause.Handle(client.Context(), &eloquentfilter.Query{
		SQL:      "select * from posts where status = ?",
		Bindings: []any{"published"},
	}, identityQuery, identityQuery)

	got := logs.String()
	if !strings.Contains(got, "eloquentFilter query") {
		t.Fatalf("expected query log, got %q", got)
	}
	if !strings.Contains(got, "eloquentFilter.query") {
		t.Fatalf("expected log type field, got %q", got)
	}
}

func TestBaseClauseSkipsFastQueriesWhenMaxTimeIsSet(t *testing.T) {
	maxTime := 30.0
	logs, client := newAppWithLogs(t, eloquentfilter.New(func(cfg *eloquentfilter.Config) {
		cfg.Log.HasKeepingQuery = true
		cfg.Log.MaxTimeQuery = &maxTime
	}))
	pkg := eloquentfilter.From(client.Context())
	clause := pkg.NewBaseClause("published", "status")

	clause.Handle(client.Context(), &eloquentfilter.Query{SQL: "select 1"}, identityQuery, identityQuery)

	if strings.Contains(logs.String(), "eloquentFilter query") {
		t.Fatalf("fast query must not log when max_time_query is 30s, got %q", logs.String())
	}
}

func TestBaseClauseRunsNextFilterBeforeApply(t *testing.T) {
	_, client := newAppWithLogs(t, eloquentfilter.New())
	pkg := eloquentfilter.From(client.Context())
	clause := pkg.NewBaseClause("published", "status")

	var order []string
	clause.Handle(client.Context(), &eloquentfilter.Query{}, func(q *eloquentfilter.Query) *eloquentfilter.Query {
		order = append(order, "next")
		return q
	}, func(q *eloquentfilter.Query) *eloquentfilter.Query {
		order = append(order, "apply")
		return q
	})

	if len(order) != 2 || order[0] != "next" || order[1] != "apply" {
		t.Fatalf("pipeline order = %v, want [next apply]", order)
	}
}

func identityQuery(q *eloquentfilter.Query) *eloquentfilter.Query {
	return q
}

func newAppWithLogs(t *testing.T, pkg *eloquentfilter.Eloquentfilter) (*bytes.Buffer, *laraveltest.Client) {
	t.Helper()
	var logs bytes.Buffer
	logger := slog.New(web.LogHandler(slog.NewTextHandler(&logs, nil)))
	prev := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() { slog.SetDefault(prev) })

	client := laraveltest.New(t, laravel.Options{
		Logger:   logger,
		Packages: []laravel.Package{pkg},
	})
	return &logs, client
}
