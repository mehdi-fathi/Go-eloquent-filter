package builder

import (
	"context"

	"github.com/mehdi-fathi/eloquent-filter/model"
)

// DBQueryFilterBuilder is the DB query-builder filter entry.
type DBQueryFilterBuilder struct {
	host    Host
	wrapper DbBuilderWrapper
	request map[string]any
}

// NewDBQueryFilterBuilder binds a DB filter builder to a host package.
func NewDBQueryFilterBuilder(host Host) *DBQueryFilterBuilder {
	return &DBQueryFilterBuilder{host: host}
}

// SetQueryBuilderWrapper stores the wrapped builder.
func (b *DBQueryFilterBuilder) SetQueryBuilderWrapper(wrapper DbBuilderWrapper) {
	b.wrapper = wrapper
}

// QueryBuilderWrapper returns the wrapped builder.
func (b *DBQueryFilterBuilder) QueryBuilderWrapper() DbBuilderWrapper {
	return b.wrapper
}

// IsUsedEloquentFilter replaces the PHP query-builder macro.
// The packages guide has no macro API, so this reads Config.Enabled.
func (b *DBQueryFilterBuilder) IsUsedEloquentFilter() bool {
	if b.host == nil {
		return false
	}
	return b.host.Enabled()
}

// SetRequest stores the request used by Apply.
func (b *DBQueryFilterBuilder) SetRequest(request map[string]any) {
	b.request = request
}

// Apply wraps the builder and runs the same DB apply path as ApplyDB.
func (b *DBQueryFilterBuilder) Apply(ctx context.Context, builder any, detectionsInjected, blackListDetections []string) (any, error) {
	b.SetQueryBuilderWrapper(NewDbBuilderWrapper(builder))
	query, _ := builder.(*model.Query)
	if query == nil || b.host == nil {
		return b.QueryBuilderWrapper().Builder(), nil
	}
	proxy, err := b.host.ApplyDBWith(ctx, query, b.request, detectionsInjected, blackListDetections)
	if err != nil {
		return nil, err
	}
	out := query
	if proxy != nil && proxy.Wrapped() != nil {
		out = proxy.Wrapped()
	}
	b.SetQueryBuilderWrapper(NewDbBuilderWrapper(out))
	return out, nil
}
