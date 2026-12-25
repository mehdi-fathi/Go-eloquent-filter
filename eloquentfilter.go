// Package eloquentfilter is a Laravel Go port of mehdi-fathi/eloquent-filter.
package eloquentfilter

import (
	"context"
	"sync"

	"go.laravel.com"

	"github.com/mehdi-fathi/eloquent-filter/builder"
	"github.com/mehdi-fathi/eloquent-filter/clause"
	"github.com/mehdi-fathi/eloquent-filter/command"
	"github.com/mehdi-fathi/eloquent-filter/detect"
	"github.com/mehdi-fathi/eloquent-filter/request"
)

// DetectorFunc reports a custom condition name for a field and its values.
type DetectorFunc = detect.DetectorFunc

// ClauseHandler applies a custom detected condition to a query.
type ClauseHandler = clause.Handler

// Eloquentfilter is the package. Install it with laravel.Options.Packages.
type Eloquentfilter struct {
	configure []func(cfg *Config)
	cfg       Config
	mu        sync.Mutex
	last      *applyState
	detectors map[string]DetectorFunc
	clauses   map[string]ClauseHandler
	rateLimit map[string]any
}

// New returns the package. Each configure function changes the settings
// that the package read from the environment.
func New(configure ...func(cfg *Config)) *Eloquentfilter {
	return &Eloquentfilter{configure: configure}
}

// Register installs the package in an application.
// Laravel may call Register more than once, so this method assigns settings; it does not append.
func (p *Eloquentfilter) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := readConfig(env)
	for _, change := range p.configure {
		change(&cfg)
	}
	p.cfg = cfg
	app.Services(p)
	app.Commands(&command.MakeEloquentFilter{Namespace: p.cfg.Namespace})
	return nil
}

// From returns the package service that ctx's application installed.
func From(ctx context.Context) *Eloquentfilter {
	return laravel.ServicesOf[*Eloquentfilter](ctx)
}

// Settings returns the settings Register loaded for this package.
func (p *Eloquentfilter) Settings() Config {
	return p.cfg
}

// RegisterDetector adds a custom detector. Injected detection names use this.
func (p *Eloquentfilter) RegisterDetector(name string, detectFn DetectorFunc) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.detectors == nil {
		p.detectors = map[string]DetectorFunc{}
	}
	p.detectors[name] = detectFn
}

// RegisterClause adds a handler for a custom condition token.
func (p *Eloquentfilter) RegisterClause(token string, handle ClauseHandler) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.clauses == nil {
		p.clauses = map[string]ClauseHandler{}
	}
	p.clauses[token] = handle
}

func (p *Eloquentfilter) detector(name string) DetectorFunc {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.detectors == nil {
		return nil
	}
	return p.detectors[name]
}

func (p *Eloquentfilter) clauseHandler(token string) ClauseHandler {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.clauses == nil {
		return nil
	}
	return p.clauses[token]
}

// LookupDetector returns a custom detector registered on this package.
func (p *Eloquentfilter) LookupDetector(name string) detect.DetectorFunc {
	return p.detector(name)
}

// CustomDetectionEnabled reports whether injected detections may run.
func (p *Eloquentfilter) CustomDetectionEnabled() bool {
	return p.cfg.EnabledCustomDetection
}

// CustomMethodSign returns the custom filter method prefix.
func (p *Eloquentfilter) CustomMethodSign() string {
	return p.cfg.CustomMethodSign
}

// LookupClause returns a custom clause handler registered on this package.
func (p *Eloquentfilter) LookupClause(token string) clause.Handler {
	return p.clauseHandler(token)
}

// MaxLimit returns the special-limit cap.
func (p *Eloquentfilter) MaxLimit() int {
	return p.cfg.MaxLimit
}

// FuzzyVariations returns the fuzzy character map.
func (p *Eloquentfilter) FuzzyVariations() map[string][]string {
	return p.cfg.FuzzySearch.CharacterVariations
}

// KeepQueryLog reports whether filter queries are logged.
func (p *Eloquentfilter) KeepQueryLog() bool {
	return p.cfg.Log.HasKeepingQuery
}

// MaxTimeQuery returns the optional slow-query threshold.
func (p *Eloquentfilter) MaxTimeQuery() *float64 {
	return p.cfg.Log.MaxTimeQuery
}

// LogType returns the query log type name.
func (p *Eloquentfilter) LogType() string {
	return p.cfg.Log.Type
}

// Enabled reports whether filtering is on.
func (p *Eloquentfilter) Enabled() bool {
	return p.cfg.Enabled
}

// NewBaseClause builds a clause bound to this package's settings.
func (p *Eloquentfilter) NewBaseClause(values any, filter string) *BaseClause {
	return clause.NewBaseClause(p, values, filter)
}

// NewDBQueryFilterBuilder binds a DB filter builder to this package.
func (p *Eloquentfilter) NewDBQueryFilterBuilder() *DBQueryFilterBuilder {
	return builder.NewDBQueryFilterBuilder(p)
}

// NewEloquentQueryFilterBuilder binds an Eloquent filter builder to this package.
func (p *Eloquentfilter) NewEloquentQueryFilterBuilder() *EloquentQueryFilterBuilder {
	return builder.NewEloquentQueryFilterBuilder(p)
}

// QueryFilterCoreFactory builds DB and Eloquent cores.
func (p *Eloquentfilter) QueryFilterCoreFactory() QueryFilterCoreFactory {
	return detect.NewQueryFilterCoreFactory(p)
}

func (p *Eloquentfilter) requestOptions() request.Options {
	return request.Options{
		RequestFilterKey: p.cfg.RequestFilterKey,
		IgnoreRequest:    p.cfg.IgnoreRequest,
		CastMethodSign:   p.cfg.CastMethodSign,
		RequestSalt:      p.cfg.RequestSalt,
	}
}

var _ detect.Host = (*Eloquentfilter)(nil)
var _ clause.Host = (*Eloquentfilter)(nil)
var _ builder.Host = (*Eloquentfilter)(nil)
