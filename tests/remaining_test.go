package eloquentfilter_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/laraveltest"

	"github.com/mehdi-fathi/eloquent-filter"
)

type rateUser struct {
	ID string
}

func (u rateUser) AuthIdentifier() string    { return u.ID }
func (u rateUser) AuthPassword() string      { return "" }
func (u rateUser) AuthRememberToken() string { return "" }

func TestEloquentRelationWhereInBetweenZeroAndChain(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	tag := tagModel()

	sql, bindings := applyEloquent(t, client, pkg, tag, map[string]any{
		"foo": map[string]any{"bam": []any{"qux", "mehdi"}},
		"baz": "joo",
	})
	low := strings.ToLower(sql)
	if !strings.Contains(low, "exists") || !strings.Contains(low, "bam") {
		t.Fatalf("relation whereIn sql = %q", sql)
	}
	if len(bindings) != 3 {
		t.Fatalf("relation whereIn bindings = %#v", bindings)
	}

	user := eloquentfilter.NewFilterModel("User", "users")
	user.SetWhiteListFilter([]string{"count_posts", "email", "created_at"})
	_, bindings = applyEloquent(t, client, pkg, user, map[string]any{
		"count_posts": map[string]any{"start": 0, "end": 200},
		"email":       "mehdifathi.developer@gmail.com",
	})
	if len(bindings) != 3 {
		t.Fatalf("between zero bindings = %#v", bindings)
	}
	got := map[string]bool{}
	for _, item := range bindings {
		got[fmt.Sprint(item)] = true
	}
	if !got["0"] || !got["200"] || !got["mehdifathi.developer@gmail.com"] {
		t.Fatalf("between zero bindings = %#v", bindings)
	}

	category := eloquentfilter.NewFilterModel("Category", "categories")
	category.SetWhiteListFilter([]string{"title", "count_posts"})
	query := queryOn("categories")
	query.Model = category
	proxy, err := pkg.ApplyEloquent(client.Context(), query, map[string]any{"title": "sport"}, category)
	if err != nil {
		t.Fatal(err)
	}
	proxy.Wrapped().DB = proxy.Wrapped().DB.WhereGt("count_posts", 10)
	sql, bindings, err = proxy.Wrapped().DB.ToSQL(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(sql), "count_posts") {
		t.Fatalf("chained where sql = %q", sql)
	}
	assertBindings(t, bindings, "sport", 10)
}

func TestAcceptMissingKeysAndEmptyWhitelist(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	tag := tagModel()
	tag.Accept = []string{"show_new_users"}
	sql, bindings := applyEloquent(t, client, pkg, tag, map[string]any{
		"google_index": "joo",
		"gmail_api":    "joo",
		"baz":          "joo",
	})
	if strings.Contains(strings.ToLower(sql), "baz") {
		t.Fatalf("missing accept keys must drop filters, sql = %q", sql)
	}
	if len(bindings) != 0 {
		t.Fatalf("bindings = %#v", bindings)
	}
	keys, _ := pkg.GetAcceptedRequest().([]string)
	if len(keys) != 1 || keys[0] != "show_new_users" {
		t.Fatalf("accepted = %#v", pkg.GetAcceptedRequest())
	}

	empty := eloquentfilter.NewFilterModel("Order", "orders")
	_, err := pkg.ApplyEloquent(client.Context(), queryOn("orders"), map[string]any{
		"role": []any{"admin", "user"},
	}, empty)
	if err == nil {
		t.Fatal("empty whitelist must reject unknown fields")
	}
}

func TestExplainLikeIgnoredSerializeAndDB(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	category := eloquentfilter.NewFilterModel("Category", "categories")
	category.SetWhiteListFilter([]string{"title", "desc", "count_posts", "created_at", "sub_cat"})
	category.Serialize = func(request map[string]any) map[string]any {
		out := map[string]any{}
		for k, v := range request {
			out[k] = v
		}
		if list, ok := request["new_title"].([]any); ok {
			trimmed := make([]any, len(list))
			for i, item := range list {
				trimmed[i] = strings.Trim(item.(string), "_")
			}
			out["title"] = trimmed
			delete(out, "new_title")
		}
		return out
	}

	proxy, err := pkg.ApplyEloquent(client.Context(), queryOn("categories"), map[string]any{
		"title": map[string]any{"like": "%sport%"},
	}, category)
	if err != nil {
		t.Fatal(err)
	}
	explained := proxy.Explain(client.Context())
	applied := explained["applied"].([]map[string]any)
	if len(applied) != 1 || applied[0]["condition"] != "WhereLike" {
		t.Fatalf("like explain = %#v", applied)
	}

	proxy, err = pkg.ApplyEloquent(client.Context(), queryOn("categories"), map[string]any{
		"new_title": []any{"__sport__"},
	}, category)
	if err != nil {
		t.Fatal(err)
	}
	explained = proxy.Explain(client.Context())
	req := explained["request"].(map[string]any)
	original := req["original"].(map[string]any)
	processed := req["processed"].(map[string]any)
	if _, ok := original["new_title"]; !ok {
		t.Fatalf("original = %#v", original)
	}
	if _, ok := processed["title"]; !ok {
		t.Fatalf("processed = %#v", processed)
	}

	category.Ignore = []string{"ignored_field"}
	proxy, err = pkg.ApplyEloquent(client.Context(), queryOn("categories"), map[string]any{
		"title":         "sport",
		"ignored_field": "value",
	}, category)
	if err != nil {
		t.Fatal(err)
	}
	explained = proxy.Explain(client.Context())
	req = explained["request"].(map[string]any)
	processed = req["processed"].(map[string]any)
	if _, ok := processed["ignored_field"]; ok {
		t.Fatalf("ignored field still processed: %#v", processed)
	}

	dbProxy, err := pkg.ApplyDB(client.Context(), queryOn("categories"), map[string]any{"title": "sport"})
	if err != nil {
		t.Fatal(err)
	}
	dbExplain := pkg.Explain(client.Context(), dbProxy.Wrapped())
	if dbExplain["driver"] != "DbBuilder" || dbExplain["table"] != "categories" {
		t.Fatalf("db explain = %#v", dbExplain)
	}
}

func TestCustomDetectionOffAndHashedSetRequest(t *testing.T) {
	off := newAppWithConfig(t, func(cfg *eloquentfilter.Config) {
		cfg.EnabledCustomDetection = false
	})
	pkg := eloquentfilter.From(off.Context())
	user := eloquentfilter.NewFilterModel("User", "users")
	user.SetWhiteListFilter([]string{"count_posts", "baz"})
	user.Injected = []string{"WhereRelationLike"}
	if _, err := pkg.ApplyEloquent(off.Context(), queryOn("users"), map[string]any{
		"count_posts": 10,
		"baz":         "boo",
	}, user); err != nil {
		t.Fatal(err)
	}
	if len(pkg.GetInjectedDetections()) != 0 {
		t.Fatalf("custom detection off must ignore injected names, got %#v", pkg.GetInjectedDetections())
	}

	client := newApp(t)
	plain := eloquentfilter.From(client.Context())
	encoded := plain.SetRequestEncoded(map[string]any{"title": "sport"}, "1234")
	if encoded != "MTIzNHsidGl0bGUiOiJzcG9ydCJ9" {
		t.Fatalf("encoded = %q", encoded)
	}
	category := eloquentfilter.NewFilterModel("Category", "categories")
	category.SetWhiteListFilter([]string{"title"})
	sql, bindings := applyEloquent(t, client, plain, category, map[string]any{"hashed_filters": encoded})
	if !strings.Contains(strings.ToLower(sql), "title") {
		t.Fatalf("hashed sql = %q", sql)
	}
	assertBindings(t, bindings, "sport")
}

func TestRateLimitUsesAuthenticatedUser(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{eloquentfilter.New(func(cfg *eloquentfilter.Config) {
			cfg.RateLimit.Enabled = true
			cfg.RateLimit.MaxAttempts = 1
		})},
	})
	userA := client.ActingAs(&rateUser{ID: "1"})
	userB := client.ActingAs(&rateUser{ID: "2"})
	pkg := eloquentfilter.From(userA.Context())
	query := queryOn("posts")
	if _, err := pkg.ApplyDB(userA.Context(), query, map[string]any{"title": "a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := pkg.ApplyDB(userA.Context(), query, map[string]any{"title": "b"}); err == nil {
		t.Fatal("same user must hit the limit")
	}
	if _, err := pkg.ApplyDB(userB.Context(), query, map[string]any{"title": "c"}); err != nil {
		t.Fatalf("other user must have a separate limit: %v", err)
	}
	info := pkg.RateLimitInfo()
	if info == nil || info["limit"] != 1 {
		t.Fatalf("rate limit info = %#v", info)
	}
}

func TestMakeEloquentFilterUserName(t *testing.T) {
	client := newApp(t)
	dir := t.TempDir()
	client.Command("eloquent-filter:filter User " + dir).AssertSuccessful()
	body, err := os.ReadFile(filepath.Join(dir, "UserFilter.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "type UserFilter struct{}") {
		t.Fatalf("generated file = %s", body)
	}
}

func TestDBQueryFilterBuilderAppliesRequest(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	filter := pkg.NewDBQueryFilterBuilder()
	filter.SetRequest(map[string]any{"title": "sport"})
	got, err := filter.Apply(client.Context(), queryOn("categories"), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	query, ok := got.(*eloquentfilter.Query)
	if !ok || query.DB == nil {
		t.Fatalf("apply = %#v", got)
	}
	sql, bindings, err := query.DB.ToSQL(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(sql), "title") {
		t.Fatalf("sql = %q", sql)
	}
	assertBindings(t, bindings, "sport")
}
