package eloquentfilter_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"github.com/mehdi-fathi/eloquent-filter"
)

func TestApplyDBWhere(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	query := &eloquentfilter.Query{DB: db.Table("categories"), Table: "categories"}
	proxy, err := pkg.ApplyDB(client.Context(), query, map[string]any{"title": "sport"})
	if err != nil {
		t.Fatal(err)
	}
	sql, bindings, err := proxy.Wrapped().DB.ToSQL(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(sql), "title") {
		t.Fatalf("sql = %q, want title condition", sql)
	}
	if len(bindings) != 1 || bindings[0] != "sport" {
		t.Fatalf("bindings = %#v, want [sport]", bindings)
	}
}

func TestApplyDBEmptyRequestReturnsSameQuery(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	query := &eloquentfilter.Query{SQL: "select 1"}
	proxy, err := pkg.ApplyDB(client.Context(), query, nil)
	if err != nil {
		t.Fatal(err)
	}
	if proxy.Wrapped() != query {
		t.Fatal("empty request must return the same query")
	}
}

func TestApplyDBDisabledReturnsSameQuery(t *testing.T) {
	client := newApp(t, laraveltest.Env(map[string]string{"EloquentFilter_ENABLED": "false"}))
	pkg := eloquentfilter.From(client.Context())
	query := &eloquentfilter.Query{DB: db.Table("categories"), Table: "categories"}
	proxy, err := pkg.ApplyDB(client.Context(), query, map[string]any{"title": "sport"})
	if err != nil {
		t.Fatal(err)
	}
	if proxy.Wrapped() != query {
		t.Fatal("disabled filter must return the same query")
	}
}

func TestSafeIdentifierAndRelationGuard(t *testing.T) {
	_ = newApp(t)
	if err := eloquentfilter.SafeIdentifier("posts"); err != nil {
		t.Fatal(err)
	}
	if err := eloquentfilter.SafeIdentifier("posts;drop"); err == nil {
		t.Fatal("bad identifier must fail")
	}
	model := eloquentfilter.NewFilterModel("User", "users")
	model.Relations = []string{"posts", "comments"}
	if err := eloquentfilter.AssertRelationPath(model, "posts.comments"); err != nil {
		t.Fatal(err)
	}
	if err := eloquentfilter.AssertRelationPath(model, "users..posts"); err == nil {
		t.Fatal(".. must fail")
	}
	if err := eloquentfilter.AssertRelationPath(model, "truncate"); err == nil {
		t.Fatal("truncate must fail")
	}
}

func TestEncoderAndFuzzyPattern(t *testing.T) {
	_ = newApp(t)
	encoded := eloquentfilter.EncodeWithSalt(`{"title":"sport"}`, "1234")
	if got := eloquentfilter.DecodeWithSalt(encoded, "1234"); got != `{"title":"sport"}` {
		t.Fatalf("decode = %q", got)
	}
	if got := eloquentfilter.DecodeWithSalt(encoded, "9999"); got != "" {
		t.Fatalf("wrong salt must return empty, got %q", got)
	}
	pattern := eloquentfilter.CreateFuzzyPattern("cat", map[string][]string{
		"a": {"a", "@", "4"},
		"t": {"t", "7"},
	})
	if pattern != "%c[a@4][t7]%" {
		t.Fatalf("pattern = %q", pattern)
	}
}

func TestRequestFilterDropsPageAndIgnore(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	_, err := pkg.ApplyDB(client.Context(), &eloquentfilter.Query{DB: db.Table("posts"), Table: "posts"}, map[string]any{
		"page":  "2",
		"title": "sport",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := pkg.FilterRequests("").(map[string]any)
	if _, ok := got["page"]; ok {
		t.Fatal("page must be removed")
	}
	if got["title"] != "sport" {
		t.Fatalf("title = %#v", got["title"])
	}
}

func TestExplainIncludesProcessedRequest(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	query := &eloquentfilter.Query{DB: db.Table("posts"), Table: "posts"}
	proxy, err := pkg.ApplyDB(client.Context(), query, map[string]any{"title": "sport"})
	if err != nil {
		t.Fatal(err)
	}
	explained := proxy.Explain(client.Context())
	if explained["enabled"] != true {
		t.Fatalf("explain = %#v", explained)
	}
	req := explained["request"].(map[string]any)
	processed := req["processed"].(map[string]any)
	if processed["title"] != "sport" {
		t.Fatalf("processed = %#v", processed)
	}
}

func TestMakeEloquentFilterCommand(t *testing.T) {
	client := newApp(t)
	dir := t.TempDir()
	client.Command("eloquent-filter:filter Post " + dir).AssertSuccessful()
	path := filepath.Join(dir, "PostFilter.go")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "type PostFilter struct{}") {
		t.Fatalf("generated file = %s", body)
	}
	client.Command("eloquent-filter:filter Post " + dir).AssertFailed()
}

func TestRateLimitDefaultOffAndLimitOn(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	if pkg.Settings().RateLimit.Enabled {
		t.Fatal("rate limiting must be off by default")
	}

	limited := newApp(t, laraveltest.Env(map[string]string{
		"EloquentFilter_RATE_LIMIT_ENABLED": "true",
		"EloquentFilter_RATE_LIMIT":         "1",
	}))
	lpkg := eloquentfilter.From(limited.Context())
	query := &eloquentfilter.Query{DB: db.Table("posts"), Table: "posts"}
	if _, err := lpkg.ApplyDB(limited.Context(), query, map[string]any{"title": "a"}); err != nil {
		t.Fatal(err)
	}
	_, err := lpkg.ApplyDB(limited.Context(), query, map[string]any{"title": "b"})
	if err == nil || !strings.Contains(err.Error(), "Too many filter requests") {
		t.Fatalf("second call error = %v", err)
	}
}

func TestEloquentWhitelistAndCustom(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	model := eloquentfilter.NewFilterModel("User", "users")
	model.SetWhiteListFilter([]string{"title"})
	query := &eloquentfilter.Query{DB: db.Table("users"), Table: "users", Model: model}
	if _, err := pkg.ApplyEloquent(client.Context(), query, map[string]any{"title": "sport"}, model); err != nil {
		t.Fatal(err)
	}
	_, err := pkg.ApplyEloquent(client.Context(), query, map[string]any{"secret": "x"}, model)
	if err == nil {
		t.Fatal("field outside whitelist must fail")
	}
}
