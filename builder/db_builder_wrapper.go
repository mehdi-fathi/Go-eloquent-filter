package builder

// DbBuilderWrapper holds a DB query builder. PHP DbBuilderWrapper only
// stores and returns that builder.
type DbBuilderWrapper struct {
	builder any
}

// NewDbBuilderWrapper stores the builder, matching PHP __construct.
func NewDbBuilderWrapper(builder any) DbBuilderWrapper {
	return DbBuilderWrapper{builder: builder}
}

// Builder returns the wrapped DB query builder.
func (w DbBuilderWrapper) Builder() any {
	return w.builder
}
