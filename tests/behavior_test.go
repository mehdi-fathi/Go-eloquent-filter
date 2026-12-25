package eloquentfilter_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"github.com/mehdi-fathi/eloquent-filter"
)

func TestApplyDBWhereInLikeOrAndOperators(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())

	sql, bindings := applyDB(t, client, pkg, "users", map[string]any{
		"username": []any{"mehdi", "ali"},
		"family":   nil,
	})
	if !strings.Contains(strings.ToLower(sql), "username") {
		t.Fatalf("whereIn sql = %q", sql)
	}
	assertBindings(t, bindings, "mehdi", "ali")

	sql, bindings = applyDB(t, client, pkg, "users", map[string]any{
		"email": map[string]any{"like": "%meh%"},
	})
	if !strings.Contains(strings.ToLower(sql), "email") {
		t.Fatalf("whereLike sql = %q", sql)
	}
	assertBindings(t, bindings, "%meh%")

	sql, bindings = applyDB(t, client, pkg, "users", map[string]any{
		"baz":         "boo",
		"count_posts": 22,
		"or":          map[string]any{"baz": "joo"},
	})
	lowOr := strings.ToLower(sql)
	if !strings.Contains(lowOr, "baz") || !strings.Contains(lowOr, "count_posts") {
		t.Fatalf("whereOr sql = %q", sql)
	}
	if len(bindings) != 3 {
		t.Fatalf("whereOr bindings = %#v", bindings)
	}

	sql, bindings = applyDB(t, client, pkg, "categories", map[string]any{
		"count_posts": map[string]any{"operator": ">", "value": 35},
	})
	if !strings.Contains(sql, ">") {
		t.Fatalf("whereByOpt sql = %q", sql)
	}
	assertBindings(t, bindings, 35)

	_, bindings = applyDB(t, client, pkg, "categories", map[string]any{
		"count_posts": map[string]any{"operator": ">", "value": 0},
	})
	assertBindings(t, bindings, 0)
}

func TestApplyDBSpecialLimitOrderAndErrors(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())

	sql, _ := applyDB(t, client, pkg, "users", map[string]any{
		"f_params": map[string]any{"limit": 25},
	})
	if !strings.Contains(strings.ToLower(sql), "limit") || !strings.Contains(sql, "20") {
		t.Fatalf("max limit sql = %q, want capped limit 20", sql)
	}

	sql, _ = applyDB(t, client, pkg, "users", map[string]any{
		"f_params": map[string]any{
			"orderBy": map[string]any{"field": "id,count_posts", "type": "ASC"},
		},
	})
	low := strings.ToLower(sql)
	if !strings.Contains(low, "order by") || !strings.Contains(low, "id") || !strings.Contains(low, "count_posts") {
		t.Fatalf("order sql = %q", sql)
	}

	_, err := pkg.ApplyDB(client.Context(), queryOn("users"), map[string]any{
		"f_params": map[string]any{
			"orderBys": map[string]any{"field": "id", "type": "ASC"},
		},
	})
	if err == nil {
		t.Fatal("unknown f_params key must fail")
	}
}

func TestApplyDBBetweenDatePartsAndNull(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())

	sql, bindings := applyDB(t, client, pkg, "tags", map[string]any{
		"created_at": map[string]any{
			"start": "2019-01-01 17:11:46",
			"end":   "2019-02-06 10:11:46",
		},
	})
	if !strings.Contains(strings.ToLower(sql), "between") {
		t.Fatalf("between sql = %q", sql)
	}
	assertBindings(t, bindings, "2019-01-01 17:11:46", "2019-02-06 10:11:46")

	sql, bindings = applyDB(t, client, pkg, "tags", map[string]any{
		"created_at": "2022-07-14",
	})
	if !strings.Contains(strings.ToLower(sql), "created_at") {
		t.Fatalf("whereDate sql = %q", sql)
	}
	assertBindings(t, bindings, "2022-07-14")

	_, bindings = applyDB(t, client, pkg, "users", map[string]any{
		"created_at": map[string]any{"year": 2024},
	})
	assertBindings(t, bindings, 2024)

	_, bindings = applyDB(t, client, pkg, "users", map[string]any{
		"created_at": map[string]any{"month": 3},
	})
	assertBindings(t, bindings, 3)

	_, bindings = applyDB(t, client, pkg, "users", map[string]any{
		"created_at": map[string]any{"day": 15},
	})
	assertBindings(t, bindings, 15)

	sql, bindings = applyDB(t, client, pkg, "users", map[string]any{
		"username": map[string]any{"null": true},
	})
	if !strings.Contains(strings.ToLower(sql), "null") {
		t.Fatalf("whereNull sql = %q", sql)
	}
	if len(bindings) != 0 {
		t.Fatalf("whereNull bindings = %#v", bindings)
	}

	sql, _ = applyDB(t, client, pkg, "users", map[string]any{
		"username": map[string]any{"not_null": true},
	})
	low := strings.ToLower(sql)
	if !strings.Contains(low, "not null") && !strings.Contains(low, "is not") {
		t.Fatalf("whereNotNull sql = %q", sql)
	}
}

func TestApplyDBFuzzyHasAndDoesntHave(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())

	sql, bindings := applyDB(t, client, pkg, "users", map[string]any{
		"name": map[string]any{"fuzzy": "jhon"},
	})
	if !strings.Contains(strings.ToLower(sql), "lower(name)") {
		t.Fatalf("fuzzy sql = %q", sql)
	}
	assertBindings(t, bindings, "%jh[o0]n%")

	_, bindings = applyDB(t, client, pkg, "users", map[string]any{
		"email": map[string]any{"fuzzy": "test@example.c0m"},
	})
	assertBindings(t, bindings, "%[t7][e3][s5$][t7]@[e3]x[a@4]mp[l1][e3].c0m%")

	_, bindings = applyDB(t, client, pkg, "users", map[string]any{
		"username": map[string]any{"fuzzy": "us3r_n4m3"},
	})
	assertBindings(t, bindings, "%u[s5$]3r_n4m3%")

	sql, bindings = applyDB(t, client, pkg, "posts", map[string]any{
		"category.name": "Technology",
	})
	low := strings.ToLower(sql)
	if !strings.Contains(low, "exists") || !strings.Contains(low, "categories") || !strings.Contains(low, "category_id") {
		t.Fatalf("whereHas sql = %q", sql)
	}
	assertBindings(t, bindings, "Technology")

	sql, bindings = applyDB(t, client, pkg, "posts", map[string]any{
		"category.name": []any{"Technology", "Science"},
		"status":        "published",
	})
	low = strings.ToLower(sql)
	if !strings.Contains(low, "exists") || !strings.Contains(low, "status") {
		t.Fatalf("whereHas array sql = %q", sql)
	}
	if len(bindings) != 3 {
		t.Fatalf("whereHas array bindings = %#v", bindings)
	}

	sql, bindings = applyDB(t, client, pkg, "tags", map[string]any{
		"doesnt_have": "categories",
		"baz":         "joo",
	})
	low = strings.ToLower(sql)
	if !strings.Contains(low, "not exists") || !strings.Contains(low, "categories") || !strings.Contains(low, "category_id") {
		t.Fatalf("whereDoesntHave sql = %q", sql)
	}
	assertBindings(t, bindings, "joo")
}

func TestApplyDBRejectsInjectedRelationSQL(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())

	_, err := pkg.ApplyDB(client.Context(), queryOn("tags"), map[string]any{
		"doesnt_have": `categories" OR 1=1 --`,
		"baz":         "joo",
	})
	if err == nil {
		t.Fatal("injected doesnt_have must fail")
	}

	_, err = pkg.ApplyDB(client.Context(), queryOn("tags"), map[string]any{
		"doesnt_have": []any{"truncate"},
	})
	if err == nil {
		t.Fatal("non-string doesnt_have must fail")
	}

	_, err = pkg.ApplyDB(client.Context(), queryOn("posts"), map[string]any{
		`category".name`: "Technology",
	})
	if err == nil {
		t.Fatal("injected whereHas must fail")
	}
}

func TestApplyDBResponseCallbackAndHashedFilters(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	proxy, err := pkg.ApplyDB(client.Context(), queryOn("categories"), map[string]any{"title": "sport"})
	if err != nil {
		t.Fatal(err)
	}
	wrapped, ok := pkg.GetResponseFilter(func(out any) any {
		return map[string]any{"data": out}
	}).(map[string]any)
	if !ok || wrapped["data"] == nil {
		t.Fatal("response callback must receive the filtered query")
	}
	if wrapped["data"] != proxy.Wrapped() && wrapped["data"] != pkg.GetResponse() {
		t.Fatalf("callback data = %#v", wrapped["data"])
	}

	encoded := pkg.GetRequestEncoded()
	if encoded == "" {
		t.Fatal("plain request must be encoded")
	}
	sql, bindings := applyDB(t, client, pkg, "categories", map[string]any{"hashed_filters": encoded})
	if !strings.Contains(strings.ToLower(sql), "title") {
		t.Fatalf("hashed filter sql = %q", sql)
	}
	assertBindings(t, bindings, "sport")
}

func TestEloquentAliasCastSerializeIgnoreAcceptAndCustom(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())

	category := eloquentfilter.NewFilterModel("Category", "categories")
	category.SetWhiteListFilter([]string{"title", "desc", "count_posts", "created_at", "sub_cat"})
	category.Casts["filterSetDesc"] = func(v any) any {
		return strings.TrimSpace(fmt.Sprint(v))
	}
	category.Serialize = func(request map[string]any) map[string]any {
		out := map[string]any{}
		for k, v := range request {
			out[k] = v
		}
		if list, ok := request["new_title"].([]any); ok {
			trimmed := make([]any, len(list))
			for i, item := range list {
				trimmed[i] = strings.Trim(fmt.Sprint(item), "_")
			}
			out["title"] = trimmed
			delete(out, "new_title")
		}
		return out
	}

	_, bindings := applyEloquent(t, client, pkg, category, map[string]any{"desc": " Best category "})
	assertBindings(t, bindings, "Best category")

	_, bindings = applyEloquent(t, client, pkg, category, map[string]any{"count_posts": 0})
	assertBindings(t, bindings, 0)

	sql, bindings := applyEloquent(t, client, pkg, category, map[string]any{
		"new_title": []any{"__mehdi__", "__ali__"},
		"family":    nil,
	})
	if !strings.Contains(strings.ToLower(sql), "title") {
		t.Fatalf("serialize sql = %q", sql)
	}
	assertBindings(t, bindings, "mehdi", "ali")

	stat := eloquentfilter.NewFilterModel("Stat", "stats")
	stat.SetWhiteListFilter([]string{"type", "national_code"})
	stat.Aliases = map[string]string{"national_code": "code"}
	stat.Respond = func(out any) any { return map[string]any{"data": out} }
	sql, bindings = applyEloquent(t, client, pkg, stat, map[string]any{"type": "mehdi", "code": 1234})
	low := strings.ToLower(sql)
	if !strings.Contains(low, "type") || !strings.Contains(low, "national_code") {
		t.Fatalf("alias sql = %q", sql)
	}
	if len(bindings) != 2 {
		t.Fatalf("alias bindings = %#v", bindings)
	}
	resp, ok := pkg.GetResponse().(map[string]any)
	if !ok || resp["data"] == nil {
		t.Fatalf("stat response = %#v", pkg.GetResponse())
	}

	tag := eloquentfilter.NewFilterModel("Tag", "tags")
	tag.SetWhiteListFilter([]string{"baz", "too", "count_posts", "created_at", "email"})
	tag.Ignore = []string{"google_index", "is_payment"}
	_, bindings = applyEloquent(t, client, pkg, tag, map[string]any{
		"baz":          "joo",
		"google_index": true,
		"is_payment":   true,
	})
	assertBindings(t, bindings, "joo")

	tag.Ignore = nil
	tag.Accept = []string{"baz"}
	_, bindings = applyEloquent(t, client, pkg, tag, map[string]any{
		"baz":          "joo",
		"google_index": true,
		"gmail_api":    "secret",
	})
	assertBindings(t, bindings, "joo")
	accepted, _ := pkg.GetAcceptedRequest().(map[string]any)
	if accepted["baz"] != "joo" {
		t.Fatalf("accepted = %#v", pkg.GetAcceptedRequest())
	}

	user := eloquentfilter.NewFilterModel("User", "users")
	user.SetWhiteListFilter([]string{"username", "email", "created_at"})
	_, bindings = applyEloquent(t, client, pkg, user, map[string]any{
		"username": "mehdi",
		"family":   nil,
		"email":    nil,
	})
	assertBindings(t, bindings, "mehdi")

	category.Overrides["filterCustomSample_like"] = func(query *eloquentfilter.Query, values any) (*eloquentfilter.Query, error) {
		query.DB = query.DB.WhereLike("title", "%"+fmt.Sprint(values)+"%", false)
		return query, nil
	}
	sql, bindings = applyEloquent(t, client, pkg, category, map[string]any{"sample_like": "sport"})
	if !strings.Contains(strings.ToLower(sql), "title") {
		t.Fatalf("custom sql = %q", sql)
	}
	assertBindings(t, bindings, "%sport%")
}

func TestEloquentHashedRequestAndExplain(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	category := eloquentfilter.NewFilterModel("Category", "categories")
	category.SetWhiteListFilter([]string{"title", "desc", "count_posts", "created_at", "sub_cat"})

	if _, err := pkg.ApplyEloquent(client.Context(), queryOn("categories"), map[string]any{"title": "sport"}, category); err != nil {
		t.Fatal(err)
	}
	if got := pkg.GetRequestEncoded(); got != "MTIzNHsidGl0bGUiOiJzcG9ydCJ9" {
		t.Fatalf("encoded = %q", got)
	}
	sql, bindings := applyEloquent(t, client, pkg, category, map[string]any{
		"hashed_filters": "MTIzNHsidGl0bGUiOiJzcG9ydCJ9",
	})
	if !strings.Contains(strings.ToLower(sql), "title") {
		t.Fatalf("hashed eloquent sql = %q", sql)
	}
	assertBindings(t, bindings, "sport")

	proxy, err := pkg.ApplyEloquent(client.Context(), queryOn("categories"), map[string]any{"title": "sport"}, category)
	if err != nil {
		t.Fatal(err)
	}
	explained := proxy.Explain(client.Context())
	if explained["driver"] != "EloquentBuilder" {
		t.Fatalf("driver = %#v", explained["driver"])
	}
	if explained["model"] != "Category" || explained["table"] != "categories" {
		t.Fatalf("explain model/table = %#v %#v", explained["model"], explained["table"])
	}
	applied := explained["applied"].([]map[string]any)
	if len(applied) != 1 || applied[0]["field"] != "title" || applied[0]["condition"] != "Where" {
		t.Fatalf("applied = %#v", applied)
	}

	disabled := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{eloquentfilter.New(func(cfg *eloquentfilter.Config) {
			cfg.Explain.Enabled = false
		})},
	})
	dpkg := eloquentfilter.From(disabled.Context())
	dproxy, err := dpkg.ApplyDB(disabled.Context(), queryOn("categories"), map[string]any{"title": "sport"})
	if err != nil {
		t.Fatal(err)
	}
	off := dproxy.Explain(disabled.Context())
	if off["enabled"] != false {
		t.Fatalf("disabled explain = %#v", off)
	}
}

func TestRequestFilterKeyAndDroppedEmptyValues(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{eloquentfilter.New(func(cfg *eloquentfilter.Config) {
			cfg.RequestFilterKey = "filter"
		})},
	})
	pkg := eloquentfilter.From(client.Context())
	user := eloquentfilter.NewFilterModel("User", "users")
	user.SetWhiteListFilter([]string{"email"})
	sql, bindings := applyEloquent(t, client, pkg, user, map[string]any{
		"filter": map[string]any{"email": "mehdifathi.developer@gmail.com"},
	})
	if !strings.Contains(strings.ToLower(sql), "email") {
		t.Fatalf("request_filter_key sql = %q", sql)
	}
	assertBindings(t, bindings, "mehdifathi.developer@gmail.com")

	plain := newApp(t)
	ppkg := eloquentfilter.From(plain.Context())
	_, bindings = applyEloquent(t, plain, ppkg, user, map[string]any{
		"email": "mehdifathi.developer@gmail.com",
		"created_at": map[string]any{
			"start": nil,
			"end":   nil,
		},
	})
	assertBindings(t, bindings, "mehdifathi.developer@gmail.com")
}

func queryOn(table string) *eloquentfilter.Query {
	return &eloquentfilter.Query{DB: db.Table(table), Table: table}
}

func applyDB(t *testing.T, client *laraveltest.Client, pkg *eloquentfilter.Eloquentfilter, table string, request map[string]any) (string, []any) {
	t.Helper()
	proxy, err := pkg.ApplyDB(client.Context(), queryOn(table), request)
	if err != nil {
		t.Fatal(err)
	}
	sql, bindings, err := proxy.Wrapped().DB.ToSQL(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return sql, bindings
}

func applyEloquent(t *testing.T, client *laraveltest.Client, pkg *eloquentfilter.Eloquentfilter, model *eloquentfilter.FilterModel, request map[string]any) (string, []any) {
	t.Helper()
	query := queryOn(model.Table)
	query.Model = model
	proxy, err := pkg.ApplyEloquent(client.Context(), query, request, model)
	if err != nil {
		t.Fatal(err)
	}
	sql, bindings, err := proxy.Wrapped().DB.ToSQL(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return sql, bindings
}

func assertBindings(t *testing.T, got []any, want ...any) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("bindings = %#v, want %#v", got, want)
	}
	for i := range want {
		if fmt.Sprint(got[i]) != fmt.Sprint(want[i]) {
			t.Fatalf("bindings = %#v, want %#v", got, want)
		}
	}
}
