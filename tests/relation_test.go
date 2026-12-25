package eloquentfilter_test

import (
	"strings"
	"testing"

	"github.com/mehdi-fathi/eloquent-filter"
)

func tagModel() *eloquentfilter.FilterModel {
	model := eloquentfilter.NewFilterModel("Tag", "tags")
	model.SetWhiteListFilter([]string{"baz", "too", "count_posts", "foo.bam", "foo.baz.bam", "created_at", "email"})
	model.Relations = []string{"foo", "foo.baz"}
	model.RelationMeta["foo"] = eloquentfilter.RelationMeta{
		Table:      "categories",
		ForeignKey: "foo_id",
		RelatedKey: "id",
	}
	model.RelationMeta["baz"] = eloquentfilter.RelationMeta{
		Table:      "stats",
		ForeignKey: "category_id",
		RelatedKey: "id",
		HasMany:    true,
	}
	return model
}

func TestEloquentRelationFiltersAndGuards(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	tag := tagModel()

	sql, bindings := applyEloquent(t, client, pkg, tag, map[string]any{
		"foo": map[string]any{"bam": "qux"},
		"baz": "joo",
	})
	low := strings.ToLower(sql)
	if !strings.Contains(low, "exists") || !strings.Contains(low, "categories") || !strings.Contains(low, "foo_id") || !strings.Contains(low, "bam") {
		t.Fatalf("whereHas sql = %q", sql)
	}
	if len(bindings) != 2 {
		t.Fatalf("whereHas bindings = %#v", bindings)
	}

	sql, bindings = applyEloquent(t, client, pkg, tag, map[string]any{
		"doesnt_have": "foo",
		"baz":         "joo",
	})
	low = strings.ToLower(sql)
	if !strings.Contains(low, "not exists") || !strings.Contains(low, "categories") {
		t.Fatalf("doesntHave sql = %q", sql)
	}
	assertBindings(t, bindings, "joo")

	sql, bindings = applyEloquent(t, client, pkg, tag, map[string]any{
		"foo": map[string]any{
			"baz": map[string]any{"bam": "qux"},
		},
		"baz": "joo",
	})
	low = strings.ToLower(sql)
	if !strings.Contains(low, "exists") || !strings.Contains(low, "stats") || !strings.Contains(low, "bam") {
		t.Fatalf("nested whereHas sql = %q", sql)
	}
	if len(bindings) != 2 {
		t.Fatalf("nested bindings = %#v", bindings)
	}

	_, err := pkg.ApplyEloquent(client.Context(), queryOn("tags"), map[string]any{
		"doesnt_have": "truncate",
	}, tag)
	if err == nil {
		t.Fatal("truncate must fail the relation guard")
	}

	tag.SetWhiteListFilter([]string{"*"})
	_, err = pkg.ApplyEloquent(client.Context(), queryOn("tags"), map[string]any{
		"truncate.id": 1,
	}, tag)
	if err == nil {
		t.Fatal("whereHas truncate must fail even with whitelist *")
	}
}

func TestEloquentLikeIsNotFlattenedAndBlacklistDropsWhere(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	user := eloquentfilter.NewFilterModel("User", "users")
	user.SetWhiteListFilter([]string{"email", "username"})

	sql, bindings := applyEloquent(t, client, pkg, user, map[string]any{
		"email": map[string]any{"like": "%meh%"},
	})
	if !strings.Contains(strings.ToLower(sql), "email") {
		t.Fatalf("like sql = %q", sql)
	}
	assertBindings(t, bindings, "%meh%")

	tag := tagModel()
	tag.Blacklist = []string{"WhereCondition"}
	sql, bindings = applyEloquent(t, client, pkg, tag, map[string]any{
		"email": []any{"mehdi", "ali"},
		"baz":   "joo",
	})
	if strings.Contains(strings.ToLower(sql), `"baz"`) {
		t.Fatalf("blacklisted Where must drop baz, sql = %q", sql)
	}
	assertBindings(t, bindings, "mehdi", "ali")
}

func TestFilterRequestsIgnoreAndCustomDetection(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	tag := tagModel()
	tag.Ignore = []string{"google_index", "is_payment"}
	if _, err := pkg.ApplyEloquent(client.Context(), queryOn("tags"), map[string]any{
		"baz":          "joo",
		"google_index": true,
		"is_payment":   true,
	}, tag); err != nil {
		t.Fatal(err)
	}
	got, _ := pkg.FilterRequests("").(map[string]any)
	if got["baz"] != "joo" {
		t.Fatalf("filterRequests = %#v", got)
	}
	if pkg.FilterRequests("baz") != "joo" {
		t.Fatalf("filterRequests baz = %#v", pkg.FilterRequests("baz"))
	}
	ignored := pkg.GetIgnoredRequest()
	if len(ignored) != 2 {
		t.Fatalf("ignored = %#v", ignored)
	}

	pkg.RegisterDetector("WhereRelationLike", func(field string, params any) string {
		m := eloquentfilter.AsMap(params)
		if m == nil {
			return ""
		}
		if m["value"] != nil && m["limit"] != nil && m["email"] != nil {
			return "WhereRelationLike"
		}
		return ""
	})
	pkg.RegisterClause("WhereRelationLike", func(query *eloquentfilter.Query, field string, values any, model *eloquentfilter.FilterModel) *eloquentfilter.Query {
		m := eloquentfilter.AsMap(values)
		query.DB = query.DB.WhereEq("count_posts", m["limit"]).WhereEq("email", m["email"])
		return query
	})

	user := eloquentfilter.NewFilterModel("User", "users")
	user.SetWhiteListFilter([]string{"baz", "count_posts", "email"})
	user.Injected = []string{"WhereRelationLike"}
	sql, bindings := applyEloquent(t, client, pkg, user, map[string]any{
		"baz": map[string]any{
			"value":               "boo",
			"limit":               10,
			"email":               "mehdifathi",
			"like_relation_value": "mehdi",
		},
		"count_posts": 10,
	})
	if !strings.Contains(strings.ToLower(sql), "email") {
		t.Fatalf("custom detection sql = %q", sql)
	}
	if len(bindings) < 2 {
		t.Fatalf("custom detection bindings = %#v", bindings)
	}
	injected := pkg.GetInjectedDetections()
	if len(injected) != 1 || injected[0] != "WhereRelationLike" {
		t.Fatalf("injected = %#v", injected)
	}

	user.LoadInject = false
	user.Injected = []string{"WhereRelationLike"}
	_, err := pkg.ApplyEloquent(client.Context(), queryOn("users"), map[string]any{
		"count_posts": 10,
		"baz": map[string]any{
			"value": "boo",
			"limit": 10,
			"email": "mehdifathi",
		},
	}, user)
	if err != nil {
		t.Fatal(err)
	}
	if len(pkg.GetInjectedDetections()) != 0 {
		t.Fatalf("LoadInject false must skip injected detections, got %#v", pkg.GetInjectedDetections())
	}
}

func TestIgnoreRequestConfig(t *testing.T) {
	configured := newAppWithConfig(t, func(cfg *eloquentfilter.Config) {
		cfg.IgnoreRequest = []string{"show_query", "new_trend"}
	})
	cpkg := eloquentfilter.From(configured.Context())
	user := eloquentfilter.NewFilterModel("User", "users")
	user.SetWhiteListFilter([]string{"email"})
	_, bindings := applyEloquent(t, configured, cpkg, user, map[string]any{
		"email":      "mehdifathi.developer@gmail.com",
		"show_query": true,
		"new_trend":  "2021",
	})
	assertBindings(t, bindings, "mehdifathi.developer@gmail.com")
}
