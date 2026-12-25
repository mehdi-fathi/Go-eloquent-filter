package detect

import (
	"fmt"
	"strings"

	"github.com/mehdi-fathi/eloquent-filter/helpers"
)

// DetectorConditionDbCondition walks DB detectors. It does not apply a whitelist.
type DetectorConditionDbCondition struct {
	detector []string
	host     Host
}

func NewDetectorConditionDbCondition(detector []string) DetectorConditionDbCondition {
	return DetectorConditionDbCondition{detector: append([]string{}, detector...)}
}

func (d DetectorConditionDbCondition) Detect(field string, params any) string {
	if field == paramDoesntHave {
		return detectNamed(d.host, "WhereDoesntHaveCondition", field, params)
	}
	for _, name := range d.detector {
		if got := detectNamed(d.host, name, field, params); got != "" {
			return got
		}
	}
	return ""
}

// DetectorConditionCondition walks Eloquent detectors and applies the whitelist.
type DetectorConditionCondition struct {
	detector []string
	host     Host
}

func NewDetectorConditionCondition(detector []string) DetectorConditionCondition {
	return DetectorConditionCondition{detector: append([]string{}, detector...)}
}

func (d DetectorConditionCondition) Detect(field string, params any, whiteList []string, hasOverride bool, className string) (string, error) {
	if field == paramDoesntHave && !hasOverride {
		if err := checkWhiteList(field, whiteList, hasOverride, className); err != nil {
			return "", err
		}
		return detectNamed(d.host, "WhereDoesntHaveCondition", field, params), nil
	}
	for _, name := range d.detector {
		if err := checkWhiteList(field, whiteList, hasOverride, className); err != nil {
			return "", err
		}
		query := ""
		if hasOverride {
			query = "WhereCustom"
		} else {
			query = detectNamed(d.host, name, field, params)
		}
		if query != "" {
			return query, nil
		}
	}
	return "", nil
}

func detectNamed(host Host, name, field string, params any) string {
	if host != nil {
		if detect := host.LookupDetector(name); detect != nil {
			return detect(field, params)
		}
	}
	if got := detectCondition(name, field, params); got != "" {
		return got
	}
	if i := strings.LastIndex(name, `\`); i >= 0 {
		return detectCondition(name[i+1:], field, params)
	}
	return ""
}

func checkWhiteList(field string, whiteList []string, hasOverride bool, className string) error {
	if fieldAllowed(field, whiteList) || reservedParam(field) || hasOverride {
		return nil
	}
	return helpers.FilterError(fmt.Sprintf("You must set %s in whiteListFilter in %s\n         or create an override method with name %s or call ignoreRequest method for ignore %s.", field, className, field, field))
}

func fieldAllowed(field string, whiteList []string) bool {
	for _, item := range whiteList {
		if item == field {
			return true
		}
	}
	if len(whiteList) > 0 && whiteList[0] == "*" {
		return true
	}
	return false
}

func reservedParam(field string) bool {
	return field == paramSpecial || field == paramOr || field == paramDoesntHave
}
