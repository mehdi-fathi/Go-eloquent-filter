package eloquentfilter

import (
	"context"

	"github.com/mehdi-fathi/eloquent-filter/clause"
	"github.com/mehdi-fathi/eloquent-filter/detect"
	"github.com/mehdi-fathi/eloquent-filter/helpers"
	"github.com/mehdi-fathi/eloquent-filter/request"
)

func resolveDB(ctx context.Context, pkg *Eloquentfilter, query *Query, req map[string]any, core *detect.QueryFilterCore, snapshot *request.FilterExplainSnapshot) *Query {
	keys := helpers.SortedKeys(req)
	clauses := []*clause.Clause{}
	for i := len(keys) - 1; i >= 0; i-- {
		field := keys[i]
		values := req[field]
		detected := core.DbFactory().BuildDetections(field, values)
		token := detect.DBBuilderQueryByCondition{}.Build(detected)
		c := clauseFromToken(pkg, token, field, values, nil)
		if snapshot != nil {
			if c != nil {
				snapshot.RecordApplied(field, detected, token, values)
			} else {
				snapshot.RecordSkipped(field, values, "no_matching_condition")
			}
		}
		if c != nil {
			clauses = append(clauses, c)
		}
	}
	out := runClauses(ctx, query, clauses)
	fillSQL(ctx, out)
	return out
}

func resolveEloquent(ctx context.Context, pkg *Eloquentfilter, query *Query, req map[string]any, core *detect.QueryFilterCore, snapshot *request.FilterExplainSnapshot, m *FilterModel) (*Query, error) {
	keys := helpers.SortedKeys(req)
	clauses := []*clause.Clause{}
	for i := len(keys) - 1; i >= 0; i-- {
		field := keys[i]
		values := req[field]
		detected, err := core.EloquentFactory().BuildDetections(field, values, m)
		if err != nil {
			return query, err
		}
		token := detect.MainBuilderQueryByCondition{}.Build(detected)
		c := clauseFromToken(pkg, token, field, values, m)
		if snapshot != nil {
			if c != nil {
				snapshot.RecordApplied(field, detected, token, values)
			} else {
				snapshot.RecordSkipped(field, values, "no_matching_condition")
			}
		}
		if c != nil {
			clauses = append(clauses, c)
		}
	}
	out := runClauses(ctx, query, clauses)
	fillSQL(ctx, out)
	return out, queryErr(out)
}

func fillSQL(ctx context.Context, query *Query) {
	if query == nil || query.DB == nil {
		return
	}
	sql, bindings, err := query.DB.ToSQL(ctx)
	if err != nil {
		return
	}
	query.SQL = sql
	query.Bindings = bindings
}

func clauseFromToken(pkg *Eloquentfilter, token, field string, values any, m *FilterModel) *clause.Clause {
	switch token {
	case "Where", "WhereBetween", "WhereByOpt", "WhereDate", "WhereHas",
		"WhereIn", "WhereLike", "WhereOr", "WhereDoesntHave", "WhereNull",
		"WhereNotNull", "Special", "WhereCustom", "Fuzzy", "WhereDay",
		"WhereMonth", "WhereYear":
		return clause.NewClause(pkg, token, field, values, m)
	default:
		if pkg != nil && pkg.clauseHandler(token) != nil {
			return clause.NewClause(pkg, token, field, values, m)
		}
		return nil
	}
}

func runClauses(ctx context.Context, query *Query, clauses []*clause.Clause) *Query {
	for _, c := range clauses {
		query = c.Handle(ctx, query, nil)
	}
	return query
}

func queryErr(query *Query) error {
	if query == nil {
		return nil
	}
	return query.Err
}
