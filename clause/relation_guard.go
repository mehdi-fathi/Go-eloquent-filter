package clause

import (
	"strings"

	"github.com/mehdi-fathi/eloquent-filter/helpers"
	"github.com/mehdi-fathi/eloquent-filter/model"
)

var dangerousMethods = map[string]bool{
	"create": true, "decrement": true, "decrementeach": true, "decrementquietly": true,
	"delete": true, "deleteorfail": true, "deletequietly": true, "destroy": true, "drop": true,
	"firstorcreate": true, "forcecreate": true, "forcedelete": true, "forcedeletequietly": true,
	"increment": true, "incrementeach": true, "incrementquietly": true, "insert": true,
	"insertgetid": true, "insertorignore": true, "push": true, "pushquietly": true,
	"restore": true, "restorequietly": true, "save": true, "saveorfail": true, "savequietly": true,
	"touch": true, "touchowners": true, "truncate": true, "update": true, "updateorcreate": true,
	"updateorinsert": true, "upsert": true,
}

// AssertRelationPath checks a relation path against model metadata.
// PHP RelationGuard parsed model source. Go receives the allowed relation names.
func AssertRelationPath(m *model.FilterModel, relation string) error {
	if relation == "" || strings.Contains(relation, "..") {
		return helpers.FilterError("Invalid relation name.")
	}
	segments := strings.Split(relation, ".")
	for _, segment := range segments {
		if !helpers.MatchRelationIdent(segment) {
			return helpers.FilterError("Invalid relation name.")
		}
		if dangerousMethods[strings.ToLower(segment)] {
			return helpers.FilterError("Invalid relation name.")
		}
		if m == nil || !relationAllowed(m, segment) {
			return helpers.FilterError("Invalid relation name.")
		}
	}
	return nil
}

func relationAllowed(m *model.FilterModel, name string) bool {
	if m.IsRelationKey(name) {
		return true
	}
	for _, rel := range m.Relations {
		for _, part := range strings.Split(rel, ".") {
			if part == name {
				return true
			}
		}
	}
	return false
}
