package request

import "github.com/mehdi-fathi/eloquent-filter/helpers"

// FilterExplainSnapshot records applied and skipped fields.
type FilterExplainSnapshot struct {
	applied []map[string]any
	skipped []map[string]any
}

func NewFilterExplainSnapshot() *FilterExplainSnapshot {
	return &FilterExplainSnapshot{}
}

func (s *FilterExplainSnapshot) Reset() {
	s.applied = nil
	s.skipped = nil
}

func (s *FilterExplainSnapshot) RecordApplied(field, condition, clause string, values any) {
	s.applied = append(s.applied, map[string]any{
		"field":     field,
		"condition": condition,
		"clause":    clause,
		"values":    values,
	})
}

func (s *FilterExplainSnapshot) RecordSkipped(field string, values any, reason string) {
	s.skipped = append(s.skipped, map[string]any{
		"field":  field,
		"values": values,
		"reason": reason,
	})
}

func (s *FilterExplainSnapshot) ToArray() map[string]any {
	applied := s.applied
	skipped := s.skipped
	if applied == nil {
		applied = []map[string]any{}
	}
	if skipped == nil {
		skipped = []map[string]any{}
	}
	return map[string]any{"applied": applied, "skipped": skipped}
}

func (s *FilterExplainSnapshot) AppliedFields() []string {
	out := make([]string, 0, len(s.applied))
	for _, row := range s.applied {
		out = append(out, helpers.AsString(row["field"]))
	}
	return out
}

// ResponseFilter stores the filtered builder and explain snapshot.
type ResponseFilter struct {
	response any
	snapshot *FilterExplainSnapshot
}

func NewResponseFilter() *ResponseFilter {
	return &ResponseFilter{snapshot: NewFilterExplainSnapshot()}
}

func (r *ResponseFilter) GetResponse() any { return r.response }

func (r *ResponseFilter) SetResponse(response any) { r.response = response }

func (r *ResponseFilter) ExplainSnapshot() *FilterExplainSnapshot { return r.snapshot }

func (r *ResponseFilter) ResetExplainSnapshot() { r.snapshot.Reset() }
