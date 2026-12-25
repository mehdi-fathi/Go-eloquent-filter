package detect

// DBBuilderQueryByCondition maps a detected DB condition to a clause token.
// PHP returned class names. Go returns the same condition token so a later
// resolver can pick the clause. There is no service container.
type DBBuilderQueryByCondition struct{}

// Name is the PHP getName value used to tell DB filtering from Eloquent.
func (DBBuilderQueryByCondition) Name() string {
	return "DbBuilder"
}

// Build returns the clause token for a detected condition.
// Known names stay as they are. An unknown non-empty name passes through.
// An empty name returns empty, matching PHP null.
func (DBBuilderQueryByCondition) Build(condition string) string {
	switch condition {
	case "Where",
		"WhereBetween",
		"WhereByOpt",
		"WhereDate",
		"WhereDoesntHave",
		"WhereHas",
		"WhereIn",
		"WhereLike",
		"WhereOr",
		"WhereNull",
		"WhereNotNull",
		"Special",
		"Fuzzy":
		return condition
	}
	switch condition {
	case whereDayClass:
		return "WhereDay"
	case whereMonthClass:
		return "WhereMonth"
	case whereYearClass:
		return "WhereYear"
	}
	if condition != "" {
		return condition
	}
	return ""
}

// MainBuilderQueryByCondition maps Eloquent condition tokens to clause tokens.
type MainBuilderQueryByCondition struct{}

func (MainBuilderQueryByCondition) Name() string { return "EloquentBuilder" }

func (MainBuilderQueryByCondition) Build(condition string) string {
	switch condition {
	case "Where", "WhereBetween", "WhereByOpt", "WhereDate", "WhereHas",
		"WhereIn", "WhereLike", "WhereOr", "WhereDoesntHave", "WhereNull",
		"WhereNotNull", "Special", "WhereCustom", "Fuzzy",
		"WhereDay", "WhereMonth", "WhereYear":
		return condition
	case whereDayClass:
		return "WhereDay"
	case whereMonthClass:
		return "WhereMonth"
	case whereYearClass:
		return "WhereYear"
	}
	if condition != "" {
		return condition
	}
	return ""
}
