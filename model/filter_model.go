package model

import "strings"

// RelationMeta is the table and keys for one Eloquent relation.
// Laravel Go query filtering uses WhereExists, so the app supplies this
// instead of PHP relation methods.
type RelationMeta struct {
	Table      string
	ForeignKey string
	RelatedKey string
	HasMany    bool
}

// FilterModel is the Go stand-in for a Filterable Eloquent model.
// Laravel Go has no model scopes, so the app fills this helper.
type FilterModel struct {
	Name         string
	Table        string
	WhiteList    []string
	Aliases      map[string]string
	Relations    []string
	RelationMeta map[string]RelationMeta
	Overrides    map[string]func(query *Query, values any) (*Query, error)
	Casts        map[string]func(any) any
	Ignore       []string
	Accept       []string
	Injected     []string
	Blacklist    []string
	LoadInject   bool
	Serialize    func(map[string]any) map[string]any
	Respond      func(any) any
}

func NewFilterModel(name, table string) *FilterModel {
	return &FilterModel{
		Name:         name,
		Table:        table,
		LoadInject:   true,
		Overrides:    map[string]func(query *Query, values any) (*Query, error){},
		Casts:        map[string]func(any) any{},
		Aliases:      map[string]string{},
		RelationMeta: map[string]RelationMeta{},
	}
}

func (m *FilterModel) IsRelationKey(name string) bool {
	if m == nil || name == "" {
		return false
	}
	for _, rel := range m.Relations {
		if rel == name || strings.HasPrefix(rel, name+".") {
			return true
		}
	}
	if _, ok := m.RelationMeta[name]; ok {
		return true
	}
	return false
}

func (m *FilterModel) LookupRelation(path, segment string) (RelationMeta, bool) {
	if m == nil {
		return RelationMeta{}, false
	}
	if meta, ok := m.RelationMeta[path]; ok {
		return meta, true
	}
	if meta, ok := m.RelationMeta[segment]; ok {
		return meta, true
	}
	return RelationMeta{}, false
}

func (m *FilterModel) WhiteListFilter() []string {
	if m == nil {
		return nil
	}
	return append([]string{}, m.WhiteList...)
}

func (m *FilterModel) SetWhiteListFilter(list []string) {
	m.WhiteList = append([]string{}, list...)
}

func (m *FilterModel) AddWhiteListFilter(value string) {
	m.WhiteList = append(m.WhiteList, value)
}

func (m *FilterModel) HasOverrideMethod(field, sign string) bool {
	if m == nil {
		return false
	}
	_, ok := m.Overrides[CustomMethodName(sign, field)]
	return ok
}

func (m *FilterModel) AliasListFilter() map[string]string {
	if m == nil {
		return nil
	}
	return m.Aliases
}

func (m *FilterModel) SerializeRequestFilter(request map[string]any) map[string]any {
	if m != nil && m.Serialize != nil {
		return m.Serialize(request)
	}
	return request
}

func (m *FilterModel) ResponseFilter(response any) any {
	if m != nil && m.Respond != nil {
		return m.Respond(response)
	}
	return response
}

func CustomMethodName(sign, field string) string {
	if field == "" {
		return sign
	}
	runes := []rune(field)
	runes[0] = unicodeUpper(runes[0])
	return sign + string(runes)
}

func unicodeUpper(r rune) rune {
	if r >= 'a' && r <= 'z' {
		return r - 32
	}
	return r
}
