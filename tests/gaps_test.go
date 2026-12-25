package eloquentfilter_test

import (
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/laraveltest"

	"github.com/mehdi-fathi/eloquent-filter"
)

func TestInvalidHashedFiltersAndDatePrefix(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	query := queryOn("categories")
	proxy, err := pkg.ApplyDB(client.Context(), query, map[string]any{
		"hashed_filters": "not-a-valid-hash",
	})
	if err != nil {
		t.Fatal(err)
	}
	if proxy.Wrapped() != query {
		t.Fatal("invalid hashed_filters must leave the query unchanged")
	}

	proxy, err = pkg.ApplyDB(client.Context(), queryOn("tags"), map[string]any{
		"created_at": "2022-07-14 12:00:00",
	})
	if err != nil {
		t.Fatal(err)
	}
	sql, bindings, err := proxy.Wrapped().DB.ToSQL(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(sql), "created_at") {
		t.Fatalf("date prefix sql = %q", sql)
	}
	assertBindings(t, bindings, "2022-07-14 12:00:00")
	applied := proxy.Explain(client.Context())["applied"].([]map[string]any)
	if len(applied) != 1 || applied[0]["condition"] != "WhereDate" {
		t.Fatalf("date prefix explain = %#v", applied)
	}

	sql, _ = applyDB(t, client, pkg, "tags", map[string]any{
		"created_at": map[string]any{"start": nil, "end": "2019-02-06 10:11:46"},
	})
	if strings.Contains(strings.ToLower(sql), "between") {
		t.Fatalf("null start must not use WhereBetween, sql = %q", sql)
	}

	sql, _ = applyDB(t, client, pkg, "users", map[string]any{
		"username": map[string]any{"null": nil},
	})
	if strings.Contains(strings.ToLower(sql), "null") {
		t.Fatalf("null:null must not use WhereNull, sql = %q", sql)
	}
}

func TestCustomSignsRateHeadersAndDangerousRelations(t *testing.T) {
	client := newAppWithConfig(t, func(cfg *eloquentfilter.Config) {
		cfg.CustomMethodSign = "filterMine"
		cfg.CastMethodSign = "filterCast"
	})
	pkg := eloquentfilter.From(client.Context())
	category := eloquentfilter.NewFilterModel("Category", "categories")
	category.SetWhiteListFilter([]string{"title", "desc"})
	category.Casts["filterCastDesc"] = func(v any) any {
		return strings.TrimSpace(v.(string))
	}
	category.Overrides["filterMineSample_like"] = func(query *eloquentfilter.Query, values any) (*eloquentfilter.Query, error) {
		query.DB = query.DB.WhereLike("title", "%"+values.(string)+"%", false)
		return query, nil
	}

	_, bindings := applyEloquent(t, client, pkg, category, map[string]any{"desc": " Best category "})
	assertBindings(t, bindings, "Best category")

	sql, bindings := applyEloquent(t, client, pkg, category, map[string]any{"sample_like": "sport"})
	if !strings.Contains(strings.ToLower(sql), "title") {
		t.Fatalf("custom sign sql = %q", sql)
	}
	assertBindings(t, bindings, "%sport%")

	limited := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{eloquentfilter.New(func(cfg *eloquentfilter.Config) {
			cfg.RateLimit.Enabled = true
			cfg.RateLimit.MaxAttempts = 2
			cfg.RateLimit.IncludeHeaders = false
		})},
	})
	lpkg := eloquentfilter.From(limited.Context())
	if _, err := lpkg.ApplyDB(limited.Context(), queryOn("posts"), map[string]any{"title": "a"}); err != nil {
		t.Fatal(err)
	}
	if lpkg.RateLimitInfo() != nil {
		t.Fatalf("headers off must skip rate limit info, got %#v", lpkg.RateLimitInfo())
	}

	plain := newApp(t)
	ppkg := eloquentfilter.From(plain.Context())
	model := eloquentfilter.NewFilterModel("GuardedItem", "guarded_items")
	model.SetWhiteListFilter([]string{"*"})
	model.Relations = []string{"comments", "notes", "notes.comments"}
	model.RelationMeta["comments"] = eloquentfilter.RelationMeta{
		Table: "comments", ForeignKey: "guarded_item_id", RelatedKey: "id", HasMany: true,
	}
	model.RelationMeta["notes"] = eloquentfilter.RelationMeta{
		Table: "notes", ForeignKey: "guarded_item_id", RelatedKey: "id", HasMany: true,
	}

	sql, bindings = applyEloquent(t, plain, ppkg, model, map[string]any{
		"comments": map[string]any{"id": 5},
	})
	if !strings.Contains(strings.ToLower(sql), "exists") || !strings.Contains(strings.ToLower(sql), "comments") {
		t.Fatalf("comments whereHas sql = %q", sql)
	}
	assertBindings(t, bindings, 5)

	sql, bindings = applyEloquent(t, plain, ppkg, model, map[string]any{
		"notes": map[string]any{"comments": map[string]any{"id": 5}},
	})
	low := strings.ToLower(sql)
	if !strings.Contains(low, "exists") || !strings.Contains(low, "notes") || !strings.Contains(low, "comments") {
		t.Fatalf("notes.comments whereHas sql = %q", sql)
	}
	assertBindings(t, bindings, 5)

	_, err := ppkg.ApplyEloquent(plain.Context(), queryOn("guarded_items"), map[string]any{
		"restore.id": 1,
	}, model)
	if err == nil {
		t.Fatal("restore must fail the relation guard")
	}
	_, err = ppkg.ApplyEloquent(plain.Context(), queryOn("guarded_items"), map[string]any{
		"doesnt_have": "increment",
	}, model)
	if err == nil {
		t.Fatal("increment must fail the relation guard")
	}
}
