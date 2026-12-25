package clause

import (
	"context"
	"strings"

	"go.laravel.com/db"

	"github.com/mehdi-fathi/eloquent-filter/helpers"
	"github.com/mehdi-fathi/eloquent-filter/model"
)

// Clause is one detected filter step.
type Clause struct {
	host   Host
	kind   string
	filter string
	values any
	model  *model.FilterModel
	base   *BaseClause
}

func NewClause(host Host, kind, filter string, values any, m *model.FilterModel) *Clause {
	return &Clause{
		host:   host,
		kind:   kind,
		filter: filter,
		values: values,
		model:  m,
		base:   NewBaseClause(host, values, filter),
	}
}

func (c *Clause) Kind() string { return c.kind }

func (c *Clause) Handle(ctx context.Context, query *model.Query, next func(*model.Query) *model.Query) *model.Query {
	return c.base.Handle(ctx, query, next, func(q *model.Query) *model.Query {
		return c.apply(q)
	})
}

func (c *Clause) apply(query *model.Query) *model.Query {
	if query == nil {
		query = &model.Query{}
	}
	if query.Err != nil {
		return query
	}
	switch c.kind {
	case "Where":
		query = c.whereEq(query)
	case "WhereLike":
		query = c.whereLike(query)
	case "WhereBetween":
		query = c.whereBetween(query)
	case "WhereByOpt":
		query = c.whereByOpt(query)
	case "WhereIn":
		query = c.whereIn(query)
	case "WhereDate":
		query = c.whereDate(query)
	case "WhereNull":
		query = c.whereNull(query, false)
	case "WhereNotNull":
		query = c.whereNull(query, true)
	case "WhereOr":
		query = c.whereOr(query)
	case "WhereDay":
		query = c.wherePart(query, "day")
	case "WhereMonth":
		query = c.wherePart(query, "month")
	case "WhereYear":
		query = c.wherePart(query, "year")
	case "Special":
		query = c.special(query)
	case "Fuzzy":
		query = c.fuzzy(query)
	case "WhereHas":
		query = c.whereHas(query)
	case "WhereDoesntHave":
		query = c.whereDoesntHave(query)
	case "WhereCustom":
		query = c.whereCustom(query)
	default:
		if c.host != nil {
			if handle := c.host.LookupClause(c.kind); handle != nil {
				return handle(query, c.filter, c.values, c.model)
			}
		}
	}
	return query
}

func (c *Clause) db(query *model.Query) *db.Query {
	if query.DB == nil {
		table := query.Table
		if table == "" {
			table = "unknown"
		}
		query.DB = db.Table(table)
	}
	return query.DB
}

func (c *Clause) whereEq(query *model.Query) *model.Query {
	query.DB = c.db(query).WhereEq(c.filter, c.values)
	return query
}

func (c *Clause) whereLike(query *model.Query) *model.Query {
	pattern := ""
	if m := helpers.AsMap(c.values); m != nil {
		pattern = helpers.AsString(m["like"])
	} else {
		pattern = helpers.AsString(c.values)
	}
	query.DB = c.db(query).WhereLike(c.filter, pattern, false)
	return query
}

func (c *Clause) whereBetween(query *model.Query) *model.Query {
	m := helpers.AsMap(c.values)
	if m == nil {
		return query
	}
	query.DB = c.db(query).WhereBetween(c.filter, m["start"], m["end"])
	return query
}

func (c *Clause) whereByOpt(query *model.Query) *model.Query {
	m := helpers.AsMap(c.values)
	if m == nil {
		query.Err = helpers.FilterError("invalid operator")
		return query
	}
	op := helpers.AsString(m["operator"])
	val := m["value"]
	q := c.db(query)
	switch op {
	case "=":
		query.DB = q.WhereEq(c.filter, val)
	case "<>", "!=":
		query.DB = q.WhereNe(c.filter, val)
	case "<":
		query.DB = q.WhereLt(c.filter, val)
	case "<=":
		query.DB = q.WhereLe(c.filter, val)
	case ">":
		query.DB = q.WhereGt(c.filter, val)
	case ">=":
		query.DB = q.WhereGe(c.filter, val)
	case "like":
		query.DB = q.WhereLike(c.filter, helpers.AsString(val), false)
	case "not like":
		query.DB = q.WhereNotLike(c.filter, helpers.AsString(val), false)
	default:
		query.Err = helpers.FilterError("invalid operator")
	}
	return query
}

func (c *Clause) whereIn(query *model.Query) *model.Query {
	values := c.values
	if m := helpers.AsMap(c.values); m != nil {
		if in, ok := m["in"]; ok {
			values = in
		}
	}
	if list := helpers.AsList(values); list != nil {
		values = list
	}
	query.DB = c.db(query).WhereIn(c.filter, values)
	return query
}

func (c *Clause) whereDate(query *model.Query) *model.Query {
	query.DB = c.db(query).WhereDate(c.filter, "=", c.values)
	return query
}

func (c *Clause) whereNull(query *model.Query, not bool) *model.Query {
	if not {
		query.DB = c.db(query).WhereNotNull(c.filter)
	} else {
		query.DB = c.db(query).WhereNull(c.filter)
	}
	return query
}

func (c *Clause) whereOr(query *model.Query) *model.Query {
	m := helpers.AsMap(c.values)
	if m == nil {
		return query
	}
	keys := helpers.SortedKeys(m)
	if len(keys) == 0 {
		return query
	}
	field := keys[0]
	query.DB = c.db(query).OrWhereEq(field, m[field])
	return query
}

func (c *Clause) wherePart(query *model.Query, part string) *model.Query {
	m := helpers.AsMap(c.values)
	if m == nil {
		return query
	}
	n := helpers.AsInt(m[part])
	switch part {
	case "day":
		query.DB = c.db(query).WhereDay(c.filter, "=", n)
	case "month":
		query.DB = c.db(query).WhereMonth(c.filter, "=", n)
	case "year":
		query.DB = c.db(query).WhereYear(c.filter, "=", n)
	}
	return query
}

func (c *Clause) special(query *model.Query) *model.Query {
	m := helpers.AsMap(c.values)
	if m == nil {
		return query
	}
	allowed := map[string]bool{"limit": true, "orderBy": true}
	for key, param := range m {
		if !allowed[key] {
			query.Err = helpers.FilterError(key + " is not in f_params array.")
			return query
		}
		if key == "orderBy" {
			ob := helpers.AsMap(param)
			if ob == nil {
				continue
			}
			fields := strings.Split(helpers.AsString(ob["field"]), ",")
			dir := strings.ToLower(helpers.AsString(ob["type"]))
			for _, field := range fields {
				field = strings.TrimSpace(field)
				if field == "" {
					continue
				}
				if dir == "desc" {
					query.DB = c.db(query).OrderByDesc(field)
				} else {
					query.DB = c.db(query).OrderBy(field)
				}
			}
			continue
		}
		limit := helpers.AsInt(param)
		if c.host != nil && c.host.MaxLimit() > 0 && limit > c.host.MaxLimit() {
			limit = c.host.MaxLimit()
		}
		query.DB = c.db(query).Limit(limit)
	}
	return query
}

func (c *Clause) fuzzy(query *model.Query) *model.Query {
	if err := helpers.SafeIdentifier(c.filter); err != nil {
		query.Err = err
		return query
	}
	value := ""
	if m := helpers.AsMap(c.values); m != nil {
		value = helpers.AsString(m["fuzzy"])
	}
	vars := map[string][]string{}
	if c.host != nil {
		vars = c.host.FuzzyVariations()
	}
	pattern := helpers.CreateFuzzyPattern(value, vars)
	query.DB = c.db(query).WhereRaw("LOWER("+c.filter+") LIKE LOWER(?)", pattern)
	return query
}

func (c *Clause) whereHas(query *model.Query) *model.Query {
	parts := strings.Split(c.filter, ".")
	column := parts[len(parts)-1]
	relation := strings.TrimSuffix(c.filter, "."+column)
	if c.model != nil {
		if err := AssertRelationPath(c.model, relation); err != nil {
			query.Err = err
			return query
		}
	} else {
		for _, segment := range strings.Split(relation, ".") {
			if err := helpers.SafeIdentifier(segment); err != nil {
				query.Err = err
				return query
			}
		}
		if err := helpers.SafeIdentifier(column); err != nil {
			query.Err = err
			return query
		}
	}
	from := query.Table
	if from == "" {
		from = "unknown"
	}
	var sub *db.Query
	if c.model != nil {
		built, err := existsForRelation(c.model, from, relation, column, c.values)
		if err != nil {
			query.Err = err
			return query
		}
		sub = built
	} else {
		table := helpers.Plural(relation)
		if err := helpers.SafeIdentifier(table); err != nil {
			query.Err = err
			return query
		}
		related := helpers.Singular(table)
		if err := helpers.SafeIdentifier(related); err != nil {
			query.Err = err
			return query
		}
		sub = db.Table(table).WhereColumn(table+".id", "=", from+"."+related+"_id")
		if list := helpers.AsList(c.values); list != nil {
			sub = sub.WhereIn(column, list)
		} else {
			sub = sub.WhereEq(column, c.values)
		}
	}
	query.DB = c.db(query).WhereExists(sub)
	return query
}

func (c *Clause) whereDoesntHave(query *model.Query) *model.Query {
	name, ok := c.values.(string)
	if !ok {
		if c.model != nil {
			query.Err = helpers.FilterError("The doesnt_have parameter must be a relation name.")
		} else {
			query.Err = helpers.FilterError("The doesnt_have parameter must be a relation or table name.")
		}
		return query
	}
	if c.model != nil {
		if err := AssertRelationPath(c.model, name); err != nil {
			query.Err = err
			return query
		}
	} else if err := helpers.SafeIdentifier(name); err != nil {
		query.Err = err
		return query
	}
	from := query.Table
	if from == "" {
		from = "unknown"
	}
	var sub *db.Query
	if c.model != nil {
		built, err := existsForRelation(c.model, from, name, "", nil)
		if err != nil {
			query.Err = err
			return query
		}
		sub = built
	} else {
		join := helpers.Singular(name)
		if err := helpers.SafeIdentifier(join); err != nil {
			query.Err = err
			return query
		}
		sub = db.Table(name).WhereColumn(name+".id", "=", from+"."+join+"_id")
	}
	query.DB = c.db(query).WhereNotExists(sub)
	return query
}

func existsForRelation(m *model.FilterModel, from, relation, column string, values any) (*db.Query, error) {
	segments := strings.Split(relation, ".")
	parentTable := from
	hops := []*db.Query{}
	path := ""
	for i, segment := range segments {
		if path == "" {
			path = segment
		} else {
			path += "." + segment
		}
		meta, ok := m.LookupRelation(path, segment)
		if !ok || meta.Table == "" {
			return nil, helpers.FilterError("Invalid relation name.")
		}
		if err := helpers.SafeIdentifier(meta.Table); err != nil {
			return nil, err
		}
		relatedKey := meta.RelatedKey
		if relatedKey == "" {
			relatedKey = "id"
		}
		foreignKey := meta.ForeignKey
		if foreignKey == "" {
			if meta.HasMany {
				foreignKey = helpers.Singular(parentTable) + "_id"
			} else {
				foreignKey = segment + "_id"
			}
		}
		if err := helpers.SafeIdentifier(relatedKey); err != nil {
			return nil, err
		}
		if err := helpers.SafeIdentifier(foreignKey); err != nil {
			return nil, err
		}
		hop := db.Table(meta.Table)
		if meta.HasMany {
			hop = hop.WhereColumn(meta.Table+"."+foreignKey, "=", parentTable+"."+relatedKey)
		} else {
			hop = hop.WhereColumn(meta.Table+"."+relatedKey, "=", parentTable+"."+foreignKey)
		}
		if i == len(segments)-1 && column != "" {
			if err := helpers.SafeIdentifier(column); err != nil {
				return nil, err
			}
			if list := helpers.AsList(values); list != nil {
				hop = hop.WhereIn(column, list)
			} else {
				hop = hop.WhereEq(column, values)
			}
		}
		hops = append(hops, hop)
		parentTable = meta.Table
	}
	if len(hops) == 0 {
		return nil, helpers.FilterError("Invalid relation name.")
	}
	for i := len(hops) - 2; i >= 0; i-- {
		hops[i] = hops[i].WhereExists(hops[i+1])
	}
	return hops[0], nil
}

func (c *Clause) whereCustom(query *model.Query) *model.Query {
	if c.model == nil {
		query.Err = helpers.FilterError("custom filter is missing")
		return query
	}
	sign := "filterCustom"
	if c.host != nil && c.host.CustomMethodSign() != "" {
		sign = c.host.CustomMethodSign()
	}
	name := model.CustomMethodName(sign, c.filter)
	fn, ok := c.model.Overrides[name]
	if !ok {
		query.Err = helpers.FilterError("You must set " + c.filter + " in whiteListFilter")
		return query
	}
	out, err := fn(query, c.values)
	if err != nil {
		query.Err = err
		return query
	}
	return out
}
