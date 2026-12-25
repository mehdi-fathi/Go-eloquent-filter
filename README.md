# eloquent-filter

Laravel Go package for `mehdi-fathi/eloquent-filter`.

Apps filter a query with `ApplyDB` or `ApplyEloquent`. There is no facade and no query-builder macro.

Import the root module. The folders below keep related files together:

| Folder | Role |
| --- | --- |
| `model/` | `Query`, `FilterModel`, relation metadata |
| `detect/` | detectors, factories, condition mapping |
| `clause/` | query clauses, logging, relation guard |
| `request/` | request cleanup, hashed filters, explain |
| `builder/` | DB and Eloquent filter builders |
| `command/` | `eloquent-filter:filter` |
| `helpers/` | identifiers, salt, fuzzy, PHP-style empty checks |
| `tests/` | package tests |

Run tests with `go test ./...`.

Env-backed settings keep the PHP names, such as `EloquentFilter_ENABLED`. Other settings keep the PHP defaults and can be changed with `New`.

## Install in a Laravel Go app

```bash
go get github.com/mehdi-fathi/eloquent-filter
```

During development, point the app at a local checkout:

```bash
go work init . ../go-eloquent-filter
```

Then list the package in `bootstrap/app.go`:

```go
Packages: []laravel.Package{eloquentfilter.New()},
```

There is no package discovery. Listing `New()` is what activates `Register`.

## Filter a query

```go
query := &eloquentfilter.Query{DB: db.Table("posts"), Table: "posts"}
proxy, err := eloquentfilter.From(r).ApplyDB(r, query, map[string]any{
    "title": "sport",
})
```

`proxy.Explain(ctx)` returns filter metadata. It does not run SQL `EXPLAIN`.

Named presets live in `Config.FilteringKeys`. Read one with `FilteringKey` and pass that map to `ApplyDB` or `ApplyEloquent`.

Eloquent-style filtering uses a `FilterModel` for the whitelist, relations, and custom methods:

```go
model := eloquentfilter.NewFilterModel("User", "users")
model.SetWhiteListFilter([]string{"*"})
model.Relations = []string{"posts"}
model.RelationMeta["posts"] = eloquentfilter.RelationMeta{
    Table:      "posts",
    ForeignKey: "user_id",
    RelatedKey: "id",
    HasMany:    true,
}
```

Relation filters use `WhereExists` / `WhereNotExists`. The queries guide does not show Eloquent `whereHas`, so the app supplies the related table and keys.

## Command

```bash
go run . eloquent-filter:filter Post
```

The command writes a Go filter file. Pass a directory as the second argument to choose the output folder.

## Notes

- Rate limiting is off by default. When it is on, a limited call returns the configured error message. The key uses `auth.ID` when a user is signed in.
- `FilterRateLimiter` was missing from the PHP package, so this port does not add that middleware.
- `WhereInCondition` can return `WhereNotIn`, but the PHP package has no `WhereNotIn` clause.
