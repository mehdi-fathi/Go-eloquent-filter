package detect

import (
	"strings"
	"time"

	"github.com/mehdi-fathi/eloquent-filter/helpers"
)

const (
	paramSpecial    = "f_params"
	paramOr         = "or"
	paramDoesntHave = "doesnt_have"
	whereDayClass   = `eloquentFilter\QueryFilter\Queries\DB\WhereDayQuery`
	whereMonthClass = `eloquentFilter\QueryFilter\Queries\DB\WhereMonthQuery`
	whereYearClass  = `eloquentFilter\QueryFilter\Queries\DB\WhereYearQuery`
	conditionNS     = `eloquentFilter\QueryFilter\Detection\ConditionsDetect\TypeQueryConditions\`
)

// DetectorFunc reports a custom condition name for a field and its values.
type DetectorFunc func(field string, params any) string

// Host supplies custom detectors and settings to detection.
type Host interface {
	LookupDetector(name string) DetectorFunc
	CustomDetectionEnabled() bool
	CustomMethodSign() string
}

// DefaultDetections is the PHP detector order. Do not change it.
func DefaultDetections() []string {
	return []string{
		"SpecialCondition",
		"WhereBetweenCondition",
		"WhereByOptCondition",
		"WhereLikeCondition",
		"WhereInCondition",
		"FuzzyCondition",
		"WhereOrCondition",
		"WhereHasCondition",
		"WhereDoesntHaveCondition",
		"WhereDateCondition",
		"WhereNullCondition",
		"WhereMonthCondition",
		"WhereYearCondition",
		"WhereDayCondition",
		"WhereCondition",
	}
}

func detectCondition(name, field string, params any) string {
	switch name {
	case "SpecialCondition":
		if field == paramSpecial {
			return "Special"
		}
	case "WhereBetweenCondition":
		m := helpers.AsMap(params)
		if helpers.PhpIsset(m, "start") && helpers.PhpIsset(m, "end") {
			return "WhereBetween"
		}
	case "WhereByOptCondition":
		m := helpers.AsMap(params)
		if m != nil && !helpers.PhpEmpty(m["operator"]) && helpers.PhpIsset(m, "value") {
			return "WhereByOpt"
		}
	case "WhereLikeCondition":
		m := helpers.AsMap(params)
		if m != nil && !helpers.PhpEmpty(m["like"]) {
			return "WhereLike"
		}
	case "WhereInCondition":
		if helpers.IsList(params) && !strings.Contains(strings.ToLower(field), ".") {
			return "WhereIn"
		}
		m := helpers.AsMap(params)
		if m != nil {
			if helpers.PhpIsset(m, "in") && helpers.IsList(m["in"]) {
				return "WhereIn"
			}
			if helpers.PhpIsset(m, "not_in") && helpers.IsList(m["not_in"]) {
				return "WhereNotIn"
			}
		}
	case "FuzzyCondition":
		m := helpers.AsMap(params)
		if helpers.PhpIsset(m, "fuzzy") {
			return "Fuzzy"
		}
	case "WhereOrCondition":
		if field == paramOr {
			return "WhereOr"
		}
	case "WhereHasCondition":
		if i := strings.Index(strings.ToLower(field), "."); i > 0 {
			return "WhereHas"
		}
	case "WhereDoesntHaveCondition":
		if field == paramDoesntHave {
			return "WhereDoesntHave"
		}
	case "WhereDateCondition":
		s, ok := params.(string)
		if ok && isPHPDate(s) {
			return "WhereDate"
		}
	case "WhereNullCondition":
		m := helpers.AsMap(params)
		if helpers.PhpIsset(m, "null") {
			return "WhereNull"
		}
		if helpers.PhpIsset(m, "not_null") {
			return "WhereNotNull"
		}
	case "WhereMonthCondition":
		m := helpers.AsMap(params)
		if m != nil && !helpers.PhpEmpty(m["month"]) {
			return whereMonthClass
		}
	case "WhereYearCondition":
		m := helpers.AsMap(params)
		if m != nil && !helpers.PhpEmpty(m["year"]) {
			return whereYearClass
		}
	case "WhereDayCondition":
		m := helpers.AsMap(params)
		if m != nil && !helpers.PhpEmpty(m["day"]) {
			return whereDayClass
		}
	case "WhereCondition":
		if params != nil {
			return "Where"
		}
	}
	return ""
}

func isPHPDate(value string) bool {
	if _, err := time.Parse("2006-01-02", value); err == nil {
		return true
	}
	if len(value) > 10 {
		if _, err := time.Parse("2006-01-02", value[:10]); err == nil {
			return true
		}
	}
	return false
}
