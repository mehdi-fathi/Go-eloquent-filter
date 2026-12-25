package helpers

import (
	"encoding/base64"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/gertd/go-pluralize"
)

var identifierRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
var relationIdentRE = regexp.MustCompile(`^[A-Za-z_\x80-\xff][A-Za-z0-9_\x80-\xff]*$`)
var inflect = pluralize.NewClient()

// SafeIdentifier rejects request values that are not plain SQL identifiers.
func SafeIdentifier(value string) error {
	if !identifierRE.MatchString(value) {
		return FilterError("Invalid relation or column name.")
	}
	return nil
}

// MatchRelationIdent reports whether value is a relation path segment.
func MatchRelationIdent(value string) bool {
	return relationIdentRE.MatchString(value)
}

func IsAssocMap(m map[string]any) bool {
	return m != nil
}

func IsList(v any) bool {
	switch v.(type) {
	case []any, []string, []int, []int64, []float64:
		return true
	default:
		return false
	}
}

func AsMap(v any) map[string]any {
	switch m := v.(type) {
	case map[string]any:
		return m
	case map[string]string:
		out := make(map[string]any, len(m))
		for k, val := range m {
			out[k] = val
		}
		return out
	default:
		return nil
	}
}

func AsList(v any) []any {
	switch list := v.(type) {
	case []any:
		return list
	case []string:
		out := make([]any, len(list))
		for i, item := range list {
			out[i] = item
		}
		return out
	case []int:
		out := make([]any, len(list))
		for i, item := range list {
			out[i] = item
		}
		return out
	case []int64:
		out := make([]any, len(list))
		for i, item := range list {
			out[i] = item
		}
		return out
	case []float64:
		out := make([]any, len(list))
		for i, item := range list {
			out[i] = item
		}
		return out
	default:
		return nil
	}
}

func PhpIsset(m map[string]any, key string) bool {
	if m == nil {
		return false
	}
	v, ok := m[key]
	return ok && v != nil
}

func PhpEmpty(v any) bool {
	if v == nil {
		return true
	}
	switch t := v.(type) {
	case string:
		return t == "" || t == "0"
	case bool:
		return !t
	case int:
		return t == 0
	case int64:
		return t == 0
	case float64:
		return t == 0
	case []any:
		return len(t) == 0
	case map[string]any:
		return len(t) == 0
	default:
		return false
	}
}

func ArraySliceKeys(request map[string]any, keys []string) map[string]any {
	out := map[string]any{}
	for _, key := range keys {
		if val, ok := request[key]; ok {
			out[key] = val
		}
	}
	return out
}

func ConvertRelationArrayRequestToStr(field string, args map[string]any) map[string]any {
	out := map[string]any{}
	var walk func(string, any)
	walk = func(prefix string, val any) {
		if list := AsList(val); list != nil {
			out[prefix] = list
			return
		}
		if m := AsMap(val); m != nil {
			_, hasStart := m["start"]
			_, hasEnd := m["end"]
			if hasStart && hasEnd {
				out[prefix] = m
				return
			}
			for key, item := range m {
				next := key
				if prefix != "" {
					next = prefix + "." + key
				}
				walk(next, item)
			}
			return
		}
		out[prefix] = val
	}
	walk(field, args)
	return out
}

func EncodeWithSalt(value, salt string) string {
	encoded := base64.StdEncoding.EncodeToString([]byte(salt + value))
	encoded = strings.ReplaceAll(encoded, "+", "-")
	encoded = strings.ReplaceAll(encoded, "/", "_")
	encoded = strings.ReplaceAll(encoded, "=", "")
	return encoded
}

func DecodeWithSalt(encoded, salt string) string {
	encoded = strings.ReplaceAll(encoded, "-", "+")
	encoded = strings.ReplaceAll(encoded, "_", "/")
	if pad := len(encoded) % 4; pad != 0 {
		encoded += strings.Repeat("=", 4-pad)
	}
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return ""
	}
	text := string(decoded)
	if strings.HasPrefix(text, salt) {
		return strings.TrimPrefix(text, salt)
	}
	return ""
}

func CreateFuzzyPattern(value string, variations map[string][]string) string {
	var b strings.Builder
	b.WriteByte('%')
	for _, r := range value {
		ch := strings.ToLower(string(r))
		vars := variations[ch]
		if len(vars) == 0 {
			vars = []string{ch}
		}
		if len(vars) > 1 {
			b.WriteByte('[')
			b.WriteString(strings.Join(vars, ""))
			b.WriteByte(']')
		} else {
			b.WriteString(vars[0])
		}
	}
	b.WriteByte('%')
	return b.String()
}

func Plural(name string) string {
	return inflect.Plural(name)
}

func Singular(name string) string {
	return inflect.Singular(name)
}

func Studly(name string) string {
	parts := strings.FieldsFunc(name, func(r rune) bool {
		return r == '_' || r == '-' || r == ' '
	})
	var b strings.Builder
	for _, part := range parts {
		if part == "" {
			continue
		}
		runes := []rune(part)
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}
	if b.Len() == 0 {
		return name
	}
	return b.String()
}

func AsString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case fmt.Stringer:
		return t.String()
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		return fmt.Sprint(v)
	}
}

func AsInt(v any) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	case string:
		n, _ := strconv.Atoi(t)
		return n
	default:
		n, _ := strconv.Atoi(fmt.Sprint(v))
		return n
	}
}

func CopyMap(in map[string]any) map[string]any {
	if in == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func SortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
