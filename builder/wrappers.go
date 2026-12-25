package builder

import (
	"context"

	"github.com/mehdi-fathi/eloquent-filter/model"
)

// Host is the package apply and explain surface used by filter builders.
type Host interface {
	Enabled() bool
	ApplyDBWith(ctx context.Context, query *model.Query, request map[string]any, injected, blacklist []string) (*FilterBuilderProxy, error)
	ApplyEloquent(ctx context.Context, query *model.Query, request map[string]any, m *model.FilterModel) (*FilterBuilderProxy, error)
	Explain(ctx context.Context, query *model.Query) map[string]any
}

// EloquentModelBuilderWrapper holds an Eloquent-style query and model.
type EloquentModelBuilderWrapper struct {
	builder *model.Query
	model   *model.FilterModel
}

func NewEloquentModelBuilderWrapper(builder *model.Query, m *model.FilterModel) EloquentModelBuilderWrapper {
	return EloquentModelBuilderWrapper{builder: builder, model: m}
}

func (w EloquentModelBuilderWrapper) Builder() *model.Query { return w.builder }

func (w EloquentModelBuilderWrapper) Model() *model.FilterModel { return w.model }

func (w EloquentModelBuilderWrapper) AliasListFilter() map[string]string {
	if w.model == nil {
		return nil
	}
	return w.model.AliasListFilter()
}

func (w EloquentModelBuilderWrapper) SerializeRequestFilter(request map[string]any) map[string]any {
	if w.model == nil {
		return request
	}
	return w.model.SerializeRequestFilter(request)
}

func (w EloquentModelBuilderWrapper) ResponseFilter(response any) any {
	if w.model == nil {
		return response
	}
	return w.model.ResponseFilter(response)
}

func CreateDbQueryBuilder(builder any) DbBuilderWrapper {
	return NewDbBuilderWrapper(builder)
}

func CreateEloquentQueryBuilder(builder *model.Query, m *model.FilterModel) EloquentModelBuilderWrapper {
	return NewEloquentModelBuilderWrapper(builder, m)
}

// FilterBuilderProxy wraps a filtered query so Explain is not SQL EXPLAIN.
type FilterBuilderProxy struct {
	host    Host
	builder *model.Query
}

func NewFilterBuilderProxy(host Host, builder *model.Query) *FilterBuilderProxy {
	return &FilterBuilderProxy{host: host, builder: builder}
}

func (p FilterBuilderProxy) Wrapped() *model.Query { return p.builder }

func (p FilterBuilderProxy) Explain(ctx context.Context) map[string]any {
	if p.host == nil {
		return map[string]any{}
	}
	return p.host.Explain(ctx, p.builder)
}
