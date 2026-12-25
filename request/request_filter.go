package request

import (
	"encoding/json"
	"strings"

	"github.com/mehdi-fathi/eloquent-filter/helpers"
	"github.com/mehdi-fathi/eloquent-filter/model"
)

// Options are the request-filter settings copied from Config.
type Options struct {
	RequestFilterKey string
	IgnoreRequest    []string
	CastMethodSign   string
	RequestSalt      int
}

// RequestFilter cleans and stores the filter request.
type RequestFilter struct {
	opts           Options
	request        map[string]any
	original       map[string]any
	accept         any
	ignore         []string
	requestEncoded string
}

func NewRequestFilter(opts Options, request map[string]any) *RequestFilter {
	return &RequestFilter{opts: opts, request: helpers.CopyMap(request)}
}

func (r *RequestFilter) SetPureRequest(request map[string]any) {
	r.request = helpers.CopyMap(request)
	r.handleRequestEncoded(request)
}

func (r *RequestFilter) SetRequestEncoded(request map[string]any, salt string) {
	raw, _ := json.Marshal(request)
	r.requestEncoded = helpers.EncodeWithSalt(string(raw), salt)
}

func (r *RequestFilter) RequestEncoded() string { return r.requestEncoded }

func (r *RequestFilter) GetRequest() map[string]any { return r.request }

func (r *RequestFilter) GetOriginalRequest() map[string]any { return r.original }

func (r *RequestFilter) GetAcceptRequest() any { return r.accept }

func (r *RequestFilter) GetIgnoreRequest() []string { return r.ignore }

func (r *RequestFilter) HandleRequestDb(ignore, accept []string) {
	r.original = helpers.CopyMap(r.request)
	r.requestAlter(ignore, accept, r.request, nil, nil)
}

func (r *RequestFilter) HandleRequest(m *model.FilterModel, ignore, accept []string) {
	r.original = helpers.CopyMap(r.request)
	serialized := r.request
	aliases := map[string]string{}
	if m != nil {
		serialized = m.SerializeRequestFilter(r.request)
		aliases = m.AliasListFilter()
	}
	r.requestAlter(ignore, accept, serialized, aliases, m)
}

func (r *RequestFilter) requestAlter(ignore, accept []string, serialized map[string]any, aliases map[string]string, m *model.FilterModel) {
	r.setRequest(serialized)
	if len(aliases) > 0 {
		r.makeAlias(aliases)
	}
	r.setFilterRequests(ignore, accept, m)
}

func (r *RequestFilter) setRequest(request map[string]any) {
	request = helpers.CopyMap(request)
	if request == nil {
		request = map[string]any{}
	}
	if page, ok := request["page"]; ok && !helpers.PhpEmpty(page) {
		delete(request, "page")
	}
	if r.opts.RequestFilterKey != "" {
		key := r.opts.RequestFilterKey
		nested := helpers.AsMap(request[key])
		if nested == nil || helpers.PhpEmpty(request[key]) {
			request = map[string]any{}
		} else {
			request = helpers.CopyMap(nested)
		}
	}
	for key, value := range request {
		if value == nil || value == "" {
			delete(request, key)
			continue
		}
		if m := helpers.AsMap(value); m != nil {
			_, hasStart := m["start"]
			_, hasEnd := m["end"]
			if hasStart && hasEnd && m["start"] == nil && m["end"] == nil {
				delete(request, key)
			}
		}
	}
	r.request = request
}

func (r *RequestFilter) setFilterRequests(ignore, accept []string, m *model.FilterModel) {
	if len(r.request) == 0 {
		return
	}
	if len(r.opts.IgnoreRequest) > 0 {
		ignore = append(append([]string{}, r.opts.IgnoreRequest...), ignore...)
	}
	if len(ignore) > 0 {
		r.ignore = append([]string{}, ignore...)
		for _, key := range ignore {
			delete(r.request, key)
		}
		r.setRequest(r.request)
	}
	if len(accept) > 0 {
		kept := helpers.ArraySliceKeys(r.request, accept)
		if len(kept) == 0 {
			r.accept = append([]string{}, accept...)
			r.request = map[string]any{}
		} else {
			r.accept = kept
			r.request = kept
		}
	}
	if m == nil {
		return
	}
	sign := "filterSet"
	if r.opts.CastMethodSign != "" {
		sign = r.opts.CastMethodSign
	}
	for name, value := range r.request {
		if cast, ok := lookupCast(m, sign, name); ok {
			value = cast(value)
			r.request[name] = value
		}
		if mapped := helpers.AsMap(value); mapped != nil && m.IsRelationKey(name) {
			flat := helpers.ConvertRelationArrayRequestToStr(name, mapped)
			delete(r.request, name)
			for k, v := range flat {
				r.request[k] = v
			}
			r.setRequest(r.request)
		}
	}
}

func (r *RequestFilter) makeAlias(aliases map[string]string) {
	next := map[string]any{}
	for key, value := range r.request {
		mapped := key
		for real, alias := range aliases {
			if alias == key {
				mapped = real
				break
			}
		}
		next[mapped] = value
	}
	r.setRequest(next)
}

func lookupCast(m *model.FilterModel, sign, name string) (func(any) any, bool) {
	if m == nil || len(m.Casts) == 0 {
		return nil, false
	}
	if cast, ok := m.Casts[model.CustomMethodName(sign, name)]; ok {
		return cast, true
	}
	if cast, ok := m.Casts[sign+name]; ok {
		return cast, true
	}
	want := strings.ToLower(sign + name)
	for key, cast := range m.Casts {
		if strings.ToLower(key) == want {
			return cast, true
		}
	}
	return nil, false
}

func (r *RequestFilter) handleRequestEncoded(request map[string]any) {
	salt := helpers.AsString(r.opts.RequestSalt)
	if r.opts.RequestSalt == 0 {
		salt = "1234"
	}
	if hashed, ok := request["hashed_filters"]; ok {
		decoded := helpers.DecodeWithSalt(helpers.AsString(hashed), salt)
		var parsed map[string]any
		if err := json.Unmarshal([]byte(decoded), &parsed); err == nil && parsed != nil {
			r.request = parsed
			return
		}
		r.request = map[string]any{}
		return
	}
	r.SetRequestEncoded(request, salt)
}
