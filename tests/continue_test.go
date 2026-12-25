package eloquentfilter_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/mehdi-fathi/eloquent-filter"
)

func TestFilteringKeysPageZeroStringAndLikeZero(t *testing.T) {
	client := newAppWithConfig(t, func(cfg *eloquentfilter.Config) {
		cfg.FilteringKeys = map[string]any{
			"title_sport_advanced": map[string]any{
				"title": "sport",
				"created_at": map[string]any{
					"start": "2019-01-01 17:11:46",
					"end":   "2019-02-06 10:11:46",
				},
				"sub_cat": []any{"news 1", "news 2"},
			},
		}
	})
	pkg := eloquentfilter.From(client.Context())
	preset := pkg.FilteringKey("title_sport_advanced")
	if preset["title"] != "sport" {
		t.Fatalf("filtering key = %#v", preset)
	}
	sql, bindings := applyDB(t, client, pkg, "categories", preset)
	low := strings.ToLower(sql)
	if !strings.Contains(low, "title") || !strings.Contains(low, "between") || !strings.Contains(low, "sub_cat") {
		t.Fatalf("filtering keys sql = %q", sql)
	}
	if len(bindings) != 5 {
		t.Fatalf("filtering keys bindings = %#v", bindings)
	}

	plain := newApp(t)
	ppkg := eloquentfilter.From(plain.Context())
	if _, err := ppkg.ApplyDB(plain.Context(), queryOn("posts"), map[string]any{
		"page":  "0",
		"title": "sport",
	}); err != nil {
		t.Fatal(err)
	}
	got, _ := ppkg.FilterRequests("").(map[string]any)
	if _, ok := got["page"]; !ok {
		t.Fatal(`page="0" must stay in the request`)
	}

	sql, bindings = applyDB(t, plain, ppkg, "users", map[string]any{
		"email": map[string]any{"like": "0"},
	})
	if strings.Contains(strings.ToLower(sql), "like") {
		t.Fatalf(`like="0" must not use WhereLike, sql = %q`, sql)
	}
	assertBindings(t, bindings, map[string]any{"like": "0"})
}

func TestApplyLogsDisabledChainAndEloquentSpecial(t *testing.T) {
	logs, client := newAppWithLogs(t, eloquentfilter.New(func(cfg *eloquentfilter.Config) {
		cfg.Log.HasKeepingQuery = true
	}))
	pkg := eloquentfilter.From(client.Context())
	if _, err := pkg.ApplyDB(client.Context(), queryOn("categories"), map[string]any{"title": "sport"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs.String(), "eloquentFilter query") {
		t.Fatalf("apply must log when keeping query is on, got %q", logs.String())
	}

	off := newApp(t, laraveltest.Env(map[string]string{"EloquentFilter_ENABLED": "false"}))
	opkg := eloquentfilter.From(off.Context())
	query := queryOn("users")
	proxy, err := opkg.ApplyDB(off.Context(), query, map[string]any{"email": "new_memeber@gmail.com"})
	if err != nil {
		t.Fatal(err)
	}
	if proxy.Wrapped() != query {
		t.Fatal("disabled filter must return the same query")
	}
	proxy.Wrapped().DB = proxy.Wrapped().DB.WhereEq("email", "mehdifathi.developer@gmail.com")
	sql, bindings, err := proxy.Wrapped().DB.ToSQL(off.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(sql), "email") {
		t.Fatalf("chained where sql = %q", sql)
	}
	assertBindings(t, bindings, "mehdifathi.developer@gmail.com")

	plain := newApp(t)
	ppkg := eloquentfilter.From(plain.Context())
	tag := eloquentfilter.NewFilterModel("Tag", "tags")
	tag.SetWhiteListFilter([]string{"baz", "too", "count_posts", "created_at", "email"})
	sql, _ = applyEloquent(t, plain, ppkg, tag, map[string]any{
		"f_params": map[string]any{"limit": 5},
	})
	if !strings.Contains(strings.ToLower(sql), "limit") || !strings.Contains(sql, "5") {
		t.Fatalf("eloquent limit sql = %q", sql)
	}
	sql, _ = applyEloquent(t, plain, ppkg, tag, map[string]any{
		"f_params": map[string]any{"limit": 25},
	})
	if !strings.Contains(sql, "20") {
		t.Fatalf("eloquent max limit sql = %q", sql)
	}
	sql, _ = applyEloquent(t, plain, ppkg, tag, map[string]any{
		"f_params": map[string]any{
			"orderBy": map[string]any{"field": "id,count_posts", "type": "DESC"},
		},
	})
	low := strings.ToLower(sql)
	if !strings.Contains(low, "order by") || !strings.Contains(low, "desc") {
		t.Fatalf("eloquent order sql = %q", sql)
	}
}

func TestEloquentMonthDayFuzzyAndWhereInKey(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	user := eloquentfilter.NewFilterModel("User", "users")
	user.SetWhiteListFilter([]string{"username", "email", "created_at", "name"})

	_, bindings := applyEloquent(t, client, pkg, user, map[string]any{
		"created_at": map[string]any{"month": 3},
	})
	assertBindings(t, bindings, 3)

	_, bindings = applyEloquent(t, client, pkg, user, map[string]any{
		"created_at": map[string]any{"day": 15},
	})
	assertBindings(t, bindings, 15)

	sql, bindings := applyEloquent(t, client, pkg, user, map[string]any{
		"email": map[string]any{"fuzzy": "test@example.c0m"},
	})
	if !strings.Contains(strings.ToLower(sql), "lower(email)") {
		t.Fatalf("fuzzy sql = %q", sql)
	}
	assertBindings(t, bindings, "%[t7][e3][s5$][t7]@[e3]x[a@4]mp[l1][e3].c0m%")

	_, bindings = applyEloquent(t, client, pkg, user, map[string]any{
		"username": map[string]any{"fuzzy": "us3r_n4m3"},
	})
	assertBindings(t, bindings, "%u[s5$]3r_n4m3%")

	sql, bindings = applyDB(t, client, pkg, "users", map[string]any{
		"username": map[string]any{"in": []any{"mehdi", "ali"}},
	})
	if !strings.Contains(strings.ToLower(sql), "username") {
		t.Fatalf("whereIn key sql = %q", sql)
	}
	assertBindings(t, bindings, "mehdi", "ali")

	sql, _ = applyDB(t, client, pkg, "users", map[string]any{
		"username": map[string]any{"not_in": []any{"mehdi"}},
	})
	if strings.Contains(strings.ToLower(sql), "not in") {
		t.Fatalf("WhereNotIn has no clause, sql = %q", sql)
	}
}

func TestDBBuilderStateWhitelistAndDefaultCommandPath(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	filter := pkg.NewDBQueryFilterBuilder()
	filter.SetRequest(map[string]any{"title": "sport"})
	if _, err := filter.Apply(client.Context(), queryOn("categories"), nil, nil); err != nil {
		t.Fatal(err)
	}
	got, _ := pkg.FilterRequests("").(map[string]any)
	if got["title"] != "sport" {
		t.Fatalf("db builder must store filter requests, got %#v", got)
	}

	tag := eloquentfilter.NewFilterModel("Tag", "tags")
	tag.SetWhiteListFilter([]string{"baz"})
	_, err := pkg.ApplyEloquent(client.Context(), queryOn("tags"), map[string]any{
		"role": []any{"admin", "user"},
	}, tag)
	if err == nil {
		t.Fatal("role outside the whitelist must fail")
	}

	category := eloquentfilter.NewFilterModel("Category", "categories")
	category.SetWhiteListFilter([]string{"title"})
	sql, bindings := applyEloquent(t, client, pkg, category, nil)
	if strings.Contains(strings.ToLower(sql), "title") {
		t.Fatalf("empty eloquent request must not filter, sql = %q", sql)
	}
	if len(bindings) != 0 {
		t.Fatalf("empty eloquent bindings = %#v", bindings)
	}

	dir := t.TempDir()
	t.Chdir(dir)
	client.Command("eloquent-filter:filter Post").AssertSuccessful()
	path := filepath.Join(dir, "App", "ModelFilters", "PostFilter.go")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "type PostFilter struct{}") {
		t.Fatalf("default command path file = %s", body)
	}
}
