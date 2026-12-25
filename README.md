# eloquent-filter

Laravel Go package for [`mehdi-fathi/eloquent-filter`](https://github.com/mehdi-fathi/eloquent-filter).

Pass a filter map and a query. The package reads each key, picks a condition, and adds the matching `WHERE` clauses. Filter a `db.Table` query with `ApplyDB`. Filter a model-style query with a whitelist and custom methods using `ApplyEloquent`.

Call `eloquentfilter.From(r)` from the handler. That service applies the filters.

## Contents

- [Install](#install)
- [Quick start](#quick-start)
- [ApplyDB or ApplyEloquent](#applydb-or-applyeloquent)
- [Filter syntax](#filter-syntax)
- [Relations](#relations)
- [Custom filters, aliases, and casts](#custom-filters-aliases-and-casts)
- [Ignore, accept, and presets](#ignore-accept-and-presets)
- [After a filter runs](#after-a-filter-runs)
- [Hashed filters](#hashed-filters)
- [Custom detections](#custom-detections)
- [Configuration](#configuration)
- [Command](#command)
- [Errors](#errors)
- [Coming from the PHP package](#coming-from-the-php-package)
- [Tests](#tests)

## Requirements

- Go 1.27 or later
- A Laravel Go app (`go.laravel.com`)

## Install

From your app directory:

```bash
go get github.com/mehdi-fathi/eloquent-filter
```

List the package in `bootstrap/app.go`. That listing is what runs `Register`:

```go
package bootstrap

import (
	eloquentfilter "github.com/mehdi-fathi/eloquent-filter"
	laravel "go.laravel.com"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{eloquentfilter.New()},
		// ...
	}
}
```

During development, point the app at a local checkout:

```bash
go work init . ../go-eloquent-filter
```

Import the root module in app code:

```go
import eloquentfilter "github.com/mehdi-fathi/eloquent-filter"
```

## Quick start

This handler lists posts from the query string.

Start the query with `db.Table`. The package filters a `*db.Query`. Use that query type here. `model.Query[Post]()` is a model builder with a different type.

Set `Query.Table`. Relation filters use that table name in the `EXISTS` subquery.

`ApplyDB` and `ApplyEloquent` take a `map[string]any`. Nested query keys such as `email[like]` and `f_params[orderBy][field]` need nested maps. Query values arrive as strings; the package accepts those strings. For a list, send `username[]=ali&username[]=mehdi`.

You can also pass a JSON body:

```go
filters, err := r.JSON[map[string]any]()
```

The quick start uses `ApplyDB` because it is the shortest path. For a public list endpoint, use [`ApplyEloquent`](#applydb-or-applyeloquent) with a whitelist.

```go
package posts

import (
	"net/url"
	"strings"

	eloquentfilter "github.com/mehdi-fathi/eloquent-filter"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

type Post struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

func Index(r *web.Request) *web.Response {
	query := &eloquentfilter.Query{
		DB:    db.Table("posts"),
		Table: "posts",
	}

	proxy, err := eloquentfilter.From(r).ApplyDB(r, query, filtersFromQuery(r.URL.Query()))
	if err != nil {
		return web.Fail(err)
	}

	posts, err := proxy.Wrapped().DB.Get[Post](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts)
}

// filtersFromQuery turns query keys such as email[like] into nested maps.
func filtersFromQuery(values url.Values) map[string]any {
	out := map[string]any{}
	for key, vals := range values {
		if len(vals) == 0 {
			continue
		}
		parts := strings.Split(strings.ReplaceAll(key, "]", ""), "[")
		var value any = vals[0]
		if len(vals) > 1 || strings.HasSuffix(key, "[]") {
			value = toAnyList(vals)
		}
		assignQueryValue(out, parts, value)
	}
	return out
}

func assignQueryValue(dst map[string]any, parts []string, value any) {
	if len(parts) == 1 || parts[1] == "" {
		dst[parts[0]] = value
		return
	}
	next, _ := dst[parts[0]].(map[string]any)
	if next == nil {
		next = map[string]any{}
		dst[parts[0]] = next
	}
	assignQueryValue(next, parts[1:], value)
}

func toAnyList(vals []string) []any {
	list := make([]any, len(vals))
	for i, v := range vals {
		list[i] = v
	}
	return list
}
```

A request to `/posts?title=sport` becomes:

```sql
select * from "posts" where "title" = 'sport'
```

You can also pass a map you build yourself:

```go
proxy, err := eloquentfilter.From(r).ApplyDB(r, query, map[string]any{
	"title": "sport",
	"email": map[string]any{"like": "%meh%"},
})
```

After filtering, keep chaining on `proxy.Wrapped().DB`:

```go
posts, err := proxy.Wrapped().DB.
	WhereEq("published", true).
	OrderByDesc("id").
	Get[Post](r)
```

`page` is dropped from the filter map, except when the value is `0` or `"0"`. Keys such as `per_page` stay in the map. Put those on `Ignore` or `Config.IgnoreRequest`.

Empty strings and `nil` values are dropped. A range with both `start` and `end` set to `nil` is dropped too.

## ApplyDB or ApplyEloquent

| Method | Use when | Whitelist |
| --- | --- | --- |
| `ApplyDB` | You filter a `db.Table` query and trust the keys you pass | No. Every remaining key can become a condition |
| `ApplyEloquent` | You expose filters to clients and want a whitelist, relations, aliases, casts, and custom methods | Yes. Unknown fields return an error |

For a public list endpoint, use `ApplyEloquent` and list the allowed fields. This handler uses the same `filtersFromQuery` helper as the quick start:

```go
func Index(r *web.Request) *web.Response {
	model := eloquentfilter.NewFilterModel("Post", "posts")
	model.SetWhiteListFilter([]string{"title", "status", "created_at"})

	query := &eloquentfilter.Query{DB: db.Table("posts"), Table: "posts"}
	proxy, err := eloquentfilter.From(r).ApplyEloquent(r, query, filtersFromQuery(r.URL.Query()), model)
	if err != nil {
		return web.Fail(err)
	}

	posts, err := proxy.Wrapped().DB.Get[Post](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(posts)
}
```

If `Query.Table` is empty, `ApplyEloquent` copies the table from the model.

`SetWhiteListFilter([]string{"*"})` allows every field. `AddWhiteListFilter("title")` adds one field. An empty whitelist rejects fields that are not reserved keys such as `f_params`, `or`, and `doesnt_have`. A custom override field can run even when it is missing from the whitelist.

These `FilterModel` fields are used by `ApplyEloquent`: whitelist, relations, aliases, casts, overrides, ignore, accept, injected detections, blacklist, serialize, and respond. `ApplyDB` reads the query and the filter map. On `ApplyDB`, ignore keys with `Config.IgnoreRequest`.

`ApplyDBWith` is the same as `ApplyDB`, plus injected and blacklisted detection names. See [Custom detections](#custom-detections).

If filtering is off, or the processed request is empty, both methods return the same query you passed in.

## Filter syntax

Each map key is a field. The value shape chooses the condition. Detectors run in a fixed order, so a nested map with `like` is a `LIKE` filter, and a plain string is equality.

| Request map | SQL idea | Kind |
| --- | --- | --- |
| `"username": "mehdi"` | `WHERE username = ?` | equality |
| `"username": []any{"mehdi", "ali"}` | `WHERE username IN (?, ?)` | list |
| `"username": map[string]any{"in": []any{"mehdi", "ali"}}` | `WHERE username IN (?, ?)` | list with an `in` key |
| `"email": map[string]any{"like": "%meh%"}` | `WHERE email LIKE ?` | like |
| `"count_posts": map[string]any{"operator": ">", "value": 35}` | `WHERE count_posts > ?` | operator |
| `"created_at": map[string]any{"start": "2019-01-01", "end": "2019-02-06"}` | `WHERE created_at BETWEEN ? AND ?` | range |
| `"created_at": "2022-07-14"` | `WHERE DATE(created_at) = ?` | date string `YYYY-MM-DD` |
| `"created_at": map[string]any{"year": 2024}` | year / month / day | also `month` and `day` |
| `"username": map[string]any{"null": true}` | `WHERE username IS NULL` | null |
| `"username": map[string]any{"not_null": true}` | `WHERE username IS NOT NULL` | not null |
| `"name": map[string]any{"fuzzy": "jhon"}` | case-insensitive fuzzy `LIKE` | fuzzy |
| `"or": map[string]any{"username": "james"}` | `OR username = ?` | or |
| `"category.name": "Technology"` | `WHERE EXISTS (...)` | relation field |
| `"category.name": []any{"Technology", "Science"}` | `WHERE EXISTS (... IN ...)` | relation list |
| `"doesnt_have": "categories"` | `WHERE NOT EXISTS (...)` | missing relation |
| `"f_params": map[string]any{"limit": 10}` | `LIMIT` | also `orderBy` |

A range needs both `start` and `end` present and not `nil`. A date string may also include a time, such as `2022-07-14 12:00:00`; the first 10 characters still count as a date.

`or` applies one field: the first key after sorting. Pass one field in the `or` map.

Fuzzy matching uses the default character map in `Config.FuzzySearch.CharacterVariations` (`a` also matches `@` and `4`, and so on). You can replace that map in `New`.

Supported operators: `=`, `<>`, `!=`, `<`, `<=`, `>`, `>=`, `like`, `not like`. Any other operator returns an error.

`f_params` accepts only `limit` and `orderBy`. `limit` is capped by `Config.MaxLimit` (default `20`). `orderBy` looks like this:

```go
"f_params": map[string]any{
	"limit": 10,
	"orderBy": map[string]any{
		"field": "id,created_at",
		"type":  "DESC",
	},
}
```

A full example:

```go
filters := map[string]any{
	"username":    []any{"ali", "mehdi"},
	"family":      "ahmadi",
	"count_posts": map[string]any{"operator": ">", "value": 10},
	"created_at": map[string]any{
		"start": "2016-05-01",
		"end":   "2020-10-01",
	},
	"f_params": map[string]any{
		"orderBy": map[string]any{"field": "id", "type": "ASC"},
	},
}
```

`username[not_in]` is detected. This package skips that field because it has no `WHERE NOT IN` clause. Use another condition, or add a [custom detection](#custom-detections).

## Relations

Relation filters use `WhereExists` and `WhereNotExists`. Laravel Go's query guide uses those methods, so the app supplies the related table and keys.

### ApplyDB

On `ApplyDB`, a dotted key is treated as a relation. The related table name is the plural of the first segment:

```go
// posts?category.name=Technology
map[string]any{"category.name": "Technology"}
```

This looks for rows in `categories` where `categories.id = posts.category_id` and `name = Technology`. A list value uses `IN` inside the subquery.

`doesnt_have` takes a table name:

```go
map[string]any{"doesnt_have": "categories"}
```

That subquery joins `categories.id = posts.category_id`. `Query.Table` must be set, or the parent table becomes `unknown`.

Relation and column names must be plain identifiers. Values such as `truncate` or SQL fragments are rejected.

### ApplyEloquent

On `ApplyEloquent`, list the relation on the model and fill `RelationMeta`:

```go
user := eloquentfilter.NewFilterModel("User", "users")
user.SetWhiteListFilter([]string{"username", "posts.title"})
user.Relations = []string{"posts"}
user.RelationMeta["posts"] = eloquentfilter.RelationMeta{
	Table:      "posts",
	ForeignKey: "user_id",
	RelatedKey: "id",
	HasMany:    true,
}
```

Then filter with a nested map or a dotted whitelist field:

```go
filters := map[string]any{
	"username": "mehdi",
	"posts":    map[string]any{"title": "sport"},
}
```

Put dotted fields such as `posts.title` on the whitelist. Nested maps for relation keys are flattened to those dotted keys. A list value still becomes `IN` inside `EXISTS`.

On `ApplyEloquent`, `doesnt_have` takes a relation name from `Relations`, for example `"posts"`.

Nested relations need each hop in `Relations` and in `RelationMeta`:

```go
user.Relations = []string{"posts", "posts.comments"}
user.RelationMeta["posts"] = eloquentfilter.RelationMeta{
	Table: "posts", ForeignKey: "user_id", RelatedKey: "id", HasMany: true,
}
user.RelationMeta["comments"] = eloquentfilter.RelationMeta{
	Table: "comments", ForeignKey: "post_id", RelatedKey: "id", HasMany: true,
}
user.SetWhiteListFilter([]string{"posts.comments.body"})
```

`HasMany: true` joins `related.foreign_key = parent.related_key`. Leave `HasMany` false for belongs-to, which joins `related.related_key = parent.foreign_key`. Empty `RelatedKey` defaults to `id`. Empty `ForeignKey` is guessed from the table or relation name.

## Custom filters, aliases, and casts

Put custom query logic on `FilterModel.Overrides`. The method name is `filterCustom` plus the field with a capital first letter. A request key `sample_like` calls `filterCustomSample_like`.

```go
category := eloquentfilter.NewFilterModel("Category", "categories")
category.SetWhiteListFilter([]string{"title", "desc"})
category.Overrides["filterCustomSample_like"] = func(query *eloquentfilter.Query, values any) (*eloquentfilter.Query, error) {
	query.DB = query.DB.WhereLike("title", "%"+values.(string)+"%", false)
	return query, nil
}
```

```go
filters := map[string]any{"sample_like": "sport"}
```

Change `Config.CustomMethodSign` if you want a different prefix.

**Aliases** let the request use a short name:

```go
stat := eloquentfilter.NewFilterModel("Stat", "stats")
stat.SetWhiteListFilter([]string{"type", "national_code"})
stat.Aliases = map[string]string{"national_code": "code"}
// request key "code" filters the national_code column
```

**Casts** change a value before filtering. The default prefix is `filterSet`:

```go
category.Casts["filterSetDesc"] = func(v any) any {
	return strings.TrimSpace(v.(string))
}
```

**Serialize** rewrites the whole request map. **Respond** rewrites the value stored by `GetResponse()`:

```go
category.Serialize = func(request map[string]any) map[string]any {
	// rename or clean keys, then return the map
	return request
}
category.Respond = func(out any) any {
	return map[string]any{"data": out}
}
```

`proxy.Wrapped()` stays a `*Query` unless `Respond` returns a `*Query`. Read rows from `proxy.Wrapped().DB`. Read the wrapped payload from `GetResponse()` or `GetResponseFilter`.

## Ignore, accept, and presets

On `ApplyEloquent`, skip keys that belong to your handler, such as `per_page`:

```go
model.Ignore = []string{"per_page", "show_query"}
```

Keep only some keys:

```go
model.Accept = []string{"title", "status"}
```

If none of the accept keys are in the request, every filter is dropped.

You can also set app-wide ignored keys:

```go
eloquentfilter.New(func(cfg *eloquentfilter.Config) {
	cfg.IgnoreRequest = []string{"per_page"}
})
```

Named presets live in `Config.FilteringKeys`. Read one with `FilteringKey` and pass that map to `ApplyDB` or `ApplyEloquent`:

```go
eloquentfilter.New(func(cfg *eloquentfilter.Config) {
	cfg.FilteringKeys = map[string]any{
		"sport_posts": map[string]any{"title": "sport"},
	}
})

preset := eloquentfilter.From(r).FilteringKey("sport_posts")
proxy, err := eloquentfilter.From(r).ApplyDB(r, query, preset)
```

If `Config.RequestFilterKey` is `"filter"`, only the nested `filter` map is used:

```text
/posts?filter[title]=sport
```

## After a filter runs

The package keeps the last apply on the service. These helpers read that state:

```go
pkg := eloquentfilter.From(r)

pkg.FilterRequests("")          // processed filter map
pkg.FilterRequests("title")     // one field
pkg.GetAcceptedRequest()
pkg.GetIgnoredRequest()
pkg.GetResponse()
pkg.Response()                  // same as GetResponse
pkg.GetResponseFilter(func(out any) any { return out })
pkg.GetRequestEncoded()         // hashed form of the request
pkg.GetInjectedDetections()
pkg.RateLimitInfo()             // limit and remaining, when rate limiting stored them
```

`proxy.Explain(ctx)` returns filter metadata: original and processed request, applied and skipped fields, driver, model, table, and the SQL with bindings.

Read `FilterRequests`, `Explain`, and `RateLimitInfo` on the same request, right after `ApplyDB` or `ApplyEloquent`. The service keeps only the last apply.

```go
explained := proxy.Explain(r)
```

Turn explain off with `EloquentFilter_EXPLAIN_ENABLED=false` or `cfg.Explain.Enabled = false`.

## Hashed filters

The package stores an encoded copy of the request. Send it back as `hashed_filters` to reuse the same filters. When `hashed_filters` is present, the package uses the decoded map and ignores the other keys:

```go
encoded := eloquentfilter.From(r).GetRequestEncoded()

proxy, err := eloquentfilter.From(r).ApplyDB(r, query, map[string]any{
	"hashed_filters": encoded,
})
```

The default salt is `1234`. Set `Config.RequestSalt` to a value of your own. An invalid hash leaves the query unchanged.

You can also encode a map yourself:

```go
encoded := pkg.SetRequestEncoded(map[string]any{"title": "sport"}, "1234")
```

## Custom detections

Use this when the built-in conditions are not enough. Register a detector and a clause, then inject the detector name.

```go
pkg := eloquentfilter.From(r)

pkg.RegisterDetector("WhereRelationLike", func(field string, params any) string {
	m := eloquentfilter.AsMap(params)
	if m != nil && m["value"] != nil && m["limit"] != nil && m["email"] != nil {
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

proxy, err := pkg.ApplyEloquent(r, query, filters, user)
```

Register detectors and clauses once, for example in a service constructor or at startup. The package service is shared by every request.

Injected detectors run before the built-in list. `LoadInject` is true on a new `FilterModel`. Set `LoadInject` to false to skip `Injected` for that model.

On `ApplyDB`, pass injected names to `ApplyDBWith`:

```go
proxy, err := pkg.ApplyDBWith(r, query, filters, []string{"WhereRelationLike"}, nil)
```

`Blacklist` removes a built-in detector, for example `WhereCondition`. Custom detection is on by default. Turn it off with `EloquentFilter_Custom_Detection_ENABLED=false`.

## Configuration

`Register` reads these environment variables. Other settings keep the defaults below and can be changed in `New`.

| Setting | Default | Env |
| --- | --- | --- |
| Filtering on | `true` | `EloquentFilter_ENABLED` |
| Custom detection | `true` | `EloquentFilter_Custom_Detection_ENABLED` |
| Explain | `true` | `EloquentFilter_EXPLAIN_ENABLED` |
| Rate limit | off | `EloquentFilter_RATE_LIMIT_ENABLED` |
| Rate limit attempts | `60` | `EloquentFilter_RATE_LIMIT` |
| Rate limit window (minutes) | `1` | `EloquentFilter_RATE_DECAY` |
| Rate limit headers flag | `true` | `EloquentFilter_RATE_LIMIT_HEADERS` |
| Rate limit message | `Too many filter requests. Please try again later.` | `EloquentFilter_RATE_LIMIT_MESSAGE` |
| Cache store name | empty | `EloquentFilter_CACHE_DRIVER` |

`EloquentFilter_CACHE_DRIVER` is stored on `Config.Cache.Store`. Rate limiting uses Laravel's rate limiter.

| Setting | Default |
| --- | --- |
| `MaxLimit` | `20` |
| `RequestSalt` | `1234` |
| `CastMethodSign` | `filterSet` |
| `CustomMethodSign` | `filterCustom` |
| `Namespace` | `App\ModelFilters\` |
| `RequestFilterKey` | empty (every key is a filter) |
| `IgnoreRequest` | empty |
| `FilteringKeys` | empty |
| Query log | off (`Log.HasKeepingQuery`) |
| Slow-query log threshold | unset (`Log.MaxTimeQuery`) |
| Fuzzy character map | built-in substitutions |

Change settings in code:

```go
Packages: []laravel.Package{
	eloquentfilter.New(func(cfg *eloquentfilter.Config) {
		cfg.MaxLimit = 50
		cfg.RequestFilterKey = "filter"
		cfg.Log.HasKeepingQuery = true
	}),
},
```

Read the loaded settings with `From(r).Settings()`.

When filtering is off, `ApplyDB` and `ApplyEloquent` return the same query you passed in.

When query logging is on, each clause writes an `eloquentFilter query` log line with SQL, bindings, and time. Set `Log.MaxTimeQuery` to log only queries slower than that many seconds.

### Rate limiting

Rate limiting is off by default. When it is on, each `ApplyDB` or `ApplyEloquent` call counts toward the limit. The key uses the signed-in user id when there is one, otherwise the request IP. A limited call returns `RateLimitError` with status `429`.

This limit runs inside `ApplyDB` and `ApplyEloquent`. When `RateLimit.IncludeHeaders` is true, read `RateLimitInfo()` for `limit` and `remaining`. Your handler can copy those values onto the response if you want rate-limit headers.

```ini
EloquentFilter_RATE_LIMIT_ENABLED=true
EloquentFilter_RATE_LIMIT=60
EloquentFilter_RATE_DECAY=1
```

## Command

The package registers `eloquent-filter:filter`. It writes a sample Go filter file.

```bash
laravel eloquent-filter:filter Post
```

That writes `App/ModelFilters/PostFilter.go`. Pass a directory as the second argument to choose the output folder:

```bash
laravel eloquent-filter:filter Post internal/filters
```

The generated type is a starting point. Wire custom behavior on `FilterModel.Overrides`, as shown above. Running the command again on an existing file fails.

During development you can also run:

```bash
go run . eloquent-filter:filter Post
```

## Errors

| Error | Status | When |
| --- | --- | --- |
| `EloquentFilterError` | `422` | Bad filter input: unknown whitelist field, invalid operator, invalid relation, unknown `f_params` key |
| `RateLimitError` | `429` | Rate limiting is on and the caller is over the limit |

Pass these errors to `web.Fail(err)` in a handler. Laravel uses the status on the error.

## Coming from the PHP package

| PHP | This package |
| --- | --- |
| `Filterable` trait and `$whiteListFilter` | `FilterModel` and `SetWhiteListFilter` |
| `User::filter($request)` | `ApplyEloquent` |
| `DB::table('users')->filter($request)` | `ApplyDB` |
| `ignoreRequest` / `AcceptRequest` | `FilterModel.Ignore` / `FilterModel.Accept` |
| `filterCustomX` | `FilterModel.Overrides["filterCustomX"]` |
| `filterSetX` | `FilterModel.Casts["filterSetX"]` |
| `$aliasListFilter` | `FilterModel.Aliases` |
| `serializeRequestFilter` / `ResponseFilter` | `Serialize` / `Respond` |
| `whereHas` | `WhereExists`, with `RelationMeta` |
| `EloquentFilter` facade | `eloquentfilter.From(r)` |
| `php artisan eloquentFilter:filter` | `eloquent-filter:filter` |

## Tests

```bash
go test ./...
```

Package tests live in `tests/` and boot a Laravel test app with `eloquentfilter.New()`.

In an app test, list the package the same way as production:

```go
client := laraveltest.New(t, laravel.Options{
	Packages: []laravel.Package{eloquentfilter.New()},
})
pkg := eloquentfilter.From(client.Context())
```

## Package layout

App code imports the root module. These folders keep related files together:

| Folder | Role |
| --- | --- |
| `model/` | `Query`, `FilterModel`, relation metadata |
| `detect/` | detectors, factories, condition mapping |
| `clause/` | query clauses, logging, relation guard |
| `request/` | request cleanup, hashed filters, explain |
| `builder/` | DB and Eloquent filter builders |
| `command/` | `eloquent-filter:filter` |
| `helpers/` | identifiers, salt, fuzzy patterns |
| `tests/` | package tests |
