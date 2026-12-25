package builder

import (
	"context"

	"github.com/mehdi-fathi/eloquent-filter/model"
)

// EloquentQueryFilterBuilder is the Eloquent-style filter entry.
type EloquentQueryFilterBuilder struct {
	host    Host
	wrapper EloquentModelBuilderWrapper
}

func NewEloquentQueryFilterBuilder(host Host) *EloquentQueryFilterBuilder {
	return &EloquentQueryFilterBuilder{host: host}
}

func (b *EloquentQueryFilterBuilder) SetQueryBuilderWrapper(wrapper EloquentModelBuilderWrapper) {
	b.wrapper = wrapper
}

func (b *EloquentQueryFilterBuilder) QueryBuilderWrapper() EloquentModelBuilderWrapper {
	return b.wrapper
}

func (b *EloquentQueryFilterBuilder) IsUsedEloquentFilter() bool {
	if b.host == nil {
		return false
	}
	return b.host.Enabled()
}

func (b *EloquentQueryFilterBuilder) NameDriver() string {
	return "EloquentBuilder"
}

func (b *EloquentQueryFilterBuilder) Apply(ctx context.Context, query *model.Query, request map[string]any, m *model.FilterModel, injected, blacklist []string) (any, error) {
	b.SetQueryBuilderWrapper(NewEloquentModelBuilderWrapper(query, m))
	if b.host == nil {
		return query, nil
	}
	if m != nil {
		if len(injected) > 0 {
			m.Injected = injected
		}
		if len(blacklist) > 0 {
			m.Blacklist = blacklist
		}
	}
	proxy, err := b.host.ApplyEloquent(ctx, query, request, m)
	if err != nil {
		return nil, err
	}
	return b.QueryBuilderWrapper().ResponseFilter(proxy.Wrapped()), nil
}
