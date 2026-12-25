package eloquentfilter_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"

	"github.com/mehdi-fathi/eloquent-filter"
)

func TestNestedRelationWhereInAndBetween(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	tag := tagModel()

	sql, bindings := applyEloquent(t, client, pkg, tag, map[string]any{
		"foo": map[string]any{
			"baz": map[string]any{"bam": []any{"qux", "mehdi"}},
			"bam": []any{"boom", "noon"},
		},
		"baz": "joo",
	})
	low := strings.ToLower(sql)
	if !strings.Contains(low, "stats") || !strings.Contains(low, "categories") {
		t.Fatalf("nested whereIn sql = %q", sql)
	}
	if len(bindings) != 5 {
		t.Fatalf("nested whereIn bindings = %#v", bindings)
	}

	user := eloquentfilter.NewFilterModel("User", "users")
	user.SetWhiteListFilter([]string{"foo.created_at", "email"})
	user.Relations = []string{"foo"}
	user.RelationMeta["foo"] = eloquentfilter.RelationMeta{
		Table:      "foo",
		ForeignKey: "user_id",
		RelatedKey: "id",
		HasMany:    true,
	}
	query := queryOn("users")
	query.DB = db.Table("users").Join("foo", "foo.user_id", "=", "users.id")
	query.Model = user
	proxy, err := pkg.ApplyEloquent(client.Context(), query, map[string]any{
		"foo": map[string]any{
			"created_at": map[string]any{
				"start": "2019-01-01 17:11:46",
				"end":   "2019-02-06 10:11:46",
			},
		},
	}, user)
	if err != nil {
		t.Fatal(err)
	}
	sql, bindings, err = proxy.Wrapped().DB.ToSQL(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(sql), "between") {
		t.Fatalf("relation between sql = %q", sql)
	}
	if len(bindings) != 2 {
		t.Fatalf("relation between bindings = %#v", bindings)
	}
}

func TestWhereInKeepsNullAndEloquentDateParts(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	tag := tagModel()

	_, bindings := applyEloquent(t, client, pkg, tag, map[string]any{
		"baz": []any{"boom", "joe", nil},
	})
	if len(bindings) != 3 {
		t.Fatalf("whereIn null bindings = %#v", bindings)
	}

	user := eloquentfilter.NewFilterModel("User", "users")
	user.SetWhiteListFilter([]string{"username", "created_at", "email"})
	sql, _ := applyEloquent(t, client, pkg, user, map[string]any{
		"username": map[string]any{"null": true},
		"email":    "mehdifathi.developer@gmail.com",
	})
	if !strings.Contains(strings.ToLower(sql), "null") {
		t.Fatalf("null sql = %q", sql)
	}

	_, bindings = applyEloquent(t, client, pkg, user, map[string]any{
		"created_at": map[string]any{"year": 2024},
	})
	assertBindings(t, bindings, 2024)

	sql, bindings = applyEloquent(t, client, pkg, user, map[string]any{
		"username": map[string]any{"fuzzy": "jhon"},
	})
	if !strings.Contains(strings.ToLower(sql), "lower(username)") {
		t.Fatalf("fuzzy sql = %q", sql)
	}
	assertBindings(t, bindings, "%jh[o0]n%")
}

func TestAddWhiteListPageZeroAndIgnoreTogether(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	category := eloquentfilter.NewFilterModel("Category", "categories")
	category.SetWhiteListFilter([]string{"title"})
	category.AddWhiteListFilter("sub_cat")
	_, bindings := applyEloquent(t, client, pkg, category, map[string]any{"sub_cat": "sport_2021"})
	assertBindings(t, bindings, "sport_2021")

	_, err := pkg.ApplyDB(client.Context(), queryOn("posts"), map[string]any{
		"page":  0,
		"title": "sport",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := pkg.FilterRequests("").(map[string]any)
	if _, ok := got["page"]; !ok {
		t.Fatal("page=0 must stay in the request")
	}

	configured := newAppWithConfig(t, func(cfg *eloquentfilter.Config) {
		cfg.IgnoreRequest = []string{"show_query", "new_trend"}
	})
	cpkg := eloquentfilter.From(configured.Context())
	user := eloquentfilter.NewFilterModel("User", "users")
	user.SetWhiteListFilter([]string{"email", "id"})
	user.Ignore = []string{"id"}
	_, bindings = applyEloquent(t, configured, cpkg, user, map[string]any{
		"email":      "mehdifathi.developer@gmail.com",
		"id":         99,
		"show_query": true,
		"new_trend":  "2021",
	})
	assertBindings(t, bindings, "mehdifathi.developer@gmail.com")
}

func TestNestedDoesntHaveAndGuardShapes(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	model := eloquentfilter.NewFilterModel("GuardedItem", "guarded_items")
	model.SetWhiteListFilter([]string{"*"})
	model.Relations = []string{"comments", "notes", "notes.comments"}
	model.RelationMeta["comments"] = eloquentfilter.RelationMeta{
		Table:      "comments",
		ForeignKey: "guarded_item_id",
		RelatedKey: "id",
		HasMany:    true,
	}
	model.RelationMeta["notes"] = eloquentfilter.RelationMeta{
		Table:      "notes",
		ForeignKey: "guarded_item_id",
		RelatedKey: "id",
		HasMany:    true,
	}

	sql, _ := applyEloquent(t, client, pkg, model, map[string]any{"doesnt_have": "notes.comments"})
	low := strings.ToLower(sql)
	if !strings.Contains(low, "not exists") || !strings.Contains(low, "notes") || !strings.Contains(low, "comments") {
		t.Fatalf("nested doesntHave sql = %q", sql)
	}

	_, err := pkg.ApplyEloquent(client.Context(), queryOn("guarded_items"), map[string]any{
		"doesnt_have": "comments.truncate",
	}, model)
	if err == nil {
		t.Fatal("comments.truncate must fail")
	}

	_, err = pkg.ApplyEloquent(client.Context(), queryOn("guarded_items"), map[string]any{
		"doesnt_have": map[string]any{"like": "truncate"},
	}, model)
	if err == nil {
		t.Fatal("non-string doesnt_have must fail")
	}
}

func TestExplainInjectedRegisterTwiceAndEloquentBuilder(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	pkg.RegisterDetector("WhereRelationLike", func(field string, params any) string {
		m := eloquentfilter.AsMap(params)
		if m != nil && m["value"] != nil && m["limit"] != nil && m["email"] != nil {
			return "WhereRelationLike"
		}
		return ""
	})
	pkg.RegisterClause("WhereRelationLike", func(query *eloquentfilter.Query, field string, values any, model *eloquentfilter.FilterModel) *eloquentfilter.Query {
		return query
	})
	user := eloquentfilter.NewFilterModel("User", "users")
	user.SetWhiteListFilter([]string{"baz", "count_posts"})
	user.Injected = []string{"WhereRelationLike"}
	proxy, err := pkg.ApplyEloquent(client.Context(), queryOn("users"), map[string]any{
		"baz": map[string]any{
			"value": "boo",
			"limit": 10,
			"email": "mehdifathi",
		},
		"count_posts": 10,
	}, user)
	if err != nil {
		t.Fatal(err)
	}
	explained := proxy.Explain(client.Context())
	detections := explained["detections"].(map[string]any)
	injected, _ := detections["injected"].([]string)
	if len(injected) != 1 || injected[0] != "WhereRelationLike" {
		t.Fatalf("explain injected = %#v", detections["injected"])
	}

	if _, err := pkg.ApplyEloquent(client.Context(), queryOn("users"), map[string]any{"count_posts": 10}, user); err != nil {
		t.Fatal(err)
	}
	if eloquentfilter.From(client.Context()) == nil {
		t.Fatal("a second apply must still find the package service")
	}

	builder := pkg.NewEloquentQueryFilterBuilder()
	category := eloquentfilter.NewFilterModel("Category", "categories")
	category.SetWhiteListFilter([]string{"title"})
	got, err := builder.Apply(client.Context(), queryOn("categories"), map[string]any{"title": "sport"}, category, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	query, ok := got.(*eloquentfilter.Query)
	if !ok || query.DB == nil {
		t.Fatalf("eloquent builder apply = %#v", got)
	}
}

func TestCarBlacklistAndUserFilterSuffix(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	car := eloquentfilter.NewFilterModel("Car", "cars")
	car.SetWhiteListFilter([]string{"name", "model", "count_driver", "created_at"})
	car.Blacklist = []string{"WhereCondition"}
	sql, bindings := applyEloquent(t, client, pkg, car, map[string]any{
		"name":  []any{"mehdi", "ali"},
		"model": "joo",
	})
	if strings.Contains(strings.ToLower(sql), `"model"`) {
		t.Fatalf("car blacklist must drop model where, sql = %q", sql)
	}
	assertBindings(t, bindings, "mehdi", "ali")

	dir := t.TempDir()
	client.Command("eloquent-filter:filter UserFilter " + dir).AssertSuccessful()
}
