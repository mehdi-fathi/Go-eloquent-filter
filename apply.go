package eloquentfilter

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"github.com/mehdi-fathi/eloquent-filter/builder"
	"github.com/mehdi-fathi/eloquent-filter/detect"
	"github.com/mehdi-fathi/eloquent-filter/helpers"
	"github.com/mehdi-fathi/eloquent-filter/request"
)

type applyState struct {
	request   *request.RequestFilter
	response  *request.ResponseFilter
	core      *detect.QueryFilterCore
	injected  []string
	blacklist []string
	driver    string
}

// ApplyDB filters a DB query. This replaces the PHP query-builder filter macro.
func (p *Eloquentfilter) ApplyDB(ctx context.Context, query *Query, request map[string]any) (*FilterBuilderProxy, error) {
	return p.ApplyDBWith(ctx, query, request, nil, nil)
}

// ApplyDBWith filters a DB query with injected and blacklisted detections.
func (p *Eloquentfilter) ApplyDBWith(ctx context.Context, query *Query, req map[string]any, injected, blacklist []string) (*FilterBuilderProxy, error) {
	return p.apply(ctx, query, req, nil, nil, nil, injected, true, blacklist)
}

// FilteringKey returns one named preset from Config.FilteringKeys.
func (p *Eloquentfilter) FilteringKey(name string) map[string]any {
	if p == nil || p.cfg.FilteringKeys == nil {
		return nil
	}
	return helpers.AsMap(p.cfg.FilteringKeys[name])
}

// ApplyEloquent filters a query with model whitelist and custom methods.
func (p *Eloquentfilter) ApplyEloquent(ctx context.Context, query *Query, req map[string]any, m *FilterModel) (*FilterBuilderProxy, error) {
	var ignore, accept, injected, blacklist []string
	if m != nil {
		ignore = m.Ignore
		accept = m.Accept
		if m.LoadInject {
			injected = m.Injected
		}
		blacklist = m.Blacklist
		if query != nil && query.Table == "" {
			query.Table = m.Table
		}
		if query != nil {
			query.Model = m
		}
	}
	return p.apply(ctx, query, req, m, ignore, accept, injected, false, blacklist)
}

func (p *Eloquentfilter) apply(ctx context.Context, query *Query, reqMap map[string]any, m *FilterModel, ignore, accept, injected []string, db bool, blacklist ...[]string) (*FilterBuilderProxy, error) {
	if err := p.checkRateLimit(ctx); err != nil {
		return nil, err
	}
	var black []string
	if len(blacklist) > 0 {
		black = blacklist[0]
	}
	core := detect.NewQueryFilterCore(p, db)
	req := request.NewRequestFilter(p.requestOptions(), reqMap)
	resp := request.NewResponseFilter()
	resp.ResetExplainSnapshot()
	if len(reqMap) > 0 {
		req.SetPureRequest(reqMap)
	}
	if !p.cfg.Enabled || len(req.GetRequest()) == 0 {
		p.storeState(req, resp, core, injected, black, core.Name())
		return builder.NewFilterBuilderProxy(p, query), nil
	}
	if db {
		req.HandleRequestDb(ignore, accept)
		core.UnsetDetection(black)
		core.SetDetectionsDbInjected(injected)
		out := resolveDB(ctx, p, query, req.GetRequest(), core, resp.ExplainSnapshot())
		if out != nil && out.Err != nil {
			return nil, out.Err
		}
		resp.SetResponse(out)
		p.storeState(req, resp, core, injected, black, core.Name())
		return builder.NewFilterBuilderProxy(p, out), nil
	}
	req.HandleRequest(m, ignore, accept)
	core.UnsetDetection(black)
	core.ReloadDetectionInjected()
	core.SetDetectionsInjected(injected)
	out, err := resolveEloquent(ctx, p, query, req.GetRequest(), core, resp.ExplainSnapshot(), m)
	if err != nil {
		return nil, err
	}
	if out != nil && out.Err != nil {
		return nil, out.Err
	}
	if m != nil {
		resp.SetResponse(m.ResponseFilter(out))
	} else {
		resp.SetResponse(out)
	}
	p.storeState(req, resp, core, injected, black, core.Name())
	wrapped := out
	if m != nil {
		if got, ok := m.ResponseFilter(out).(*Query); ok {
			wrapped = got
		}
	}
	return builder.NewFilterBuilderProxy(p, wrapped), nil
}

func (p *Eloquentfilter) storeState(req *request.RequestFilter, resp *request.ResponseFilter, core *detect.QueryFilterCore, injected, black []string, driver string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.last = &applyState{request: req, response: resp, core: core, injected: injected, blacklist: black, driver: driver}
}

func (p *Eloquentfilter) FilterRequests(index string) any {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.last == nil || p.last.request == nil {
		return nil
	}
	req := p.last.request.GetRequest()
	if index == "" {
		return helpers.CopyMap(req)
	}
	return req[index]
}

func (p *Eloquentfilter) GetAcceptedRequest() any {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.last == nil || p.last.request == nil {
		return nil
	}
	return p.last.request.GetAcceptRequest()
}

func (p *Eloquentfilter) GetIgnoredRequest() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.last == nil || p.last.request == nil {
		return nil
	}
	return p.last.request.GetIgnoreRequest()
}

func (p *Eloquentfilter) GetResponse() any {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.last == nil || p.last.response == nil {
		return nil
	}
	return p.last.response.GetResponse()
}

func (p *Eloquentfilter) Response() any { return p.GetResponse() }

func (p *Eloquentfilter) GetRequestEncoded() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.last == nil || p.last.request == nil {
		return ""
	}
	return p.last.request.RequestEncoded()
}

func (p *Eloquentfilter) SetRequestEncoded(reqMap map[string]any, salt string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.last == nil || p.last.request == nil {
		p.last = &applyState{request: request.NewRequestFilter(p.requestOptions(), reqMap)}
	}
	p.last.request.SetRequestEncoded(reqMap, salt)
	return p.last.request.RequestEncoded()
}

func (p *Eloquentfilter) GetResponseFilter(callback func(any) any) any {
	if callback == nil {
		return nil
	}
	return callback(p.GetResponse())
}

func (p *Eloquentfilter) GetInjectedDetections() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.last == nil || p.last.core == nil {
		return nil
	}
	return p.last.core.InjectedDetections()
}

func (p *Eloquentfilter) Explain(ctx context.Context, query *Query) map[string]any {
	used := p.cfg.Enabled
	p.mu.Lock()
	state := p.last
	p.mu.Unlock()
	if state != nil && state.request != nil && len(state.request.GetRequest()) == 0 {
		used = false
	}
	if !p.cfg.Explain.Enabled {
		return map[string]any{"enabled": false, "used": used}
	}
	out := map[string]any{
		"enabled": true,
		"used":    used,
		"driver":  "",
		"model":   nil,
		"table":   nil,
		"request": map[string]any{},
		"detections": map[string]any{
			"injected":    nil,
			"blacklisted": nil,
		},
		"applied": []map[string]any{},
		"skipped": []map[string]any{},
		"query":   map[string]any{"sql": "", "bindings": []any{}},
	}
	if state != nil {
		out["driver"] = state.driver
		out["detections"] = map[string]any{"injected": state.injected, "blacklisted": state.blacklist}
		if state.request != nil {
			out["request"] = map[string]any{
				"original":  state.request.GetOriginalRequest(),
				"processed": state.request.GetRequest(),
				"ignored":   state.request.GetIgnoreRequest(),
				"accepted":  state.request.GetAcceptRequest(),
			}
		}
		if state.response != nil {
			snap := state.response.ExplainSnapshot().ToArray()
			out["applied"] = snap["applied"]
			out["skipped"] = snap["skipped"]
		}
	}
	if query != nil {
		if query.Model != nil {
			out["model"] = query.Model.Name
			out["table"] = query.Model.Table
		} else if query.Table != "" {
			out["table"] = query.Table
		}
		if query.DB != nil {
			sql, bindings, err := query.DB.ToSQL(ctx)
			if err == nil {
				out["query"] = map[string]any{"sql": sql, "bindings": bindings}
			}
		} else {
			out["query"] = map[string]any{"sql": query.SQL, "bindings": query.Bindings}
		}
	}
	return out
}

func (p *Eloquentfilter) checkRateLimit(ctx context.Context) error {
	if !p.cfg.RateLimit.Enabled {
		return nil
	}
	key := rateLimitKey(ctx)
	limit := rate.Per(p.cfg.RateLimit.MaxAttempts, time.Duration(p.cfg.RateLimit.DecayMinutes)*time.Minute)
	quota, err := rate.Attempt(ctx, key, limit)
	if err != nil {
		return RateLimitError{Message: p.cfg.RateLimit.ErrorMessage}
	}
	if p.cfg.RateLimit.IncludeHeaders {
		p.mu.Lock()
		p.rateLimit = map[string]any{"limit": quota.Limit, "remaining": quota.Remaining}
		p.mu.Unlock()
	}
	return nil
}

func (p *Eloquentfilter) RateLimitInfo() map[string]any {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.rateLimit == nil {
		return nil
	}
	out := map[string]any{}
	for k, v := range p.rateLimit {
		out[k] = v
	}
	return out
}

func rateLimitKey(ctx context.Context) string {
	who := auth.ID(ctx)
	path := "/"
	if r, ok := ctx.(*web.Request); ok {
		path = r.URL.Path
		if who == "" {
			who = r.IP()
		}
	}
	if who == "" {
		who = "guest"
	}
	sum := sha1.Sum([]byte(fmt.Sprintf("%s|%s|%s", who, path, "eloquentfilter")))
	return hex.EncodeToString(sum[:])
}
