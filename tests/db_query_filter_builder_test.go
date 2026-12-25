package eloquentfilter_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/mehdi-fathi/eloquent-filter"
)

func TestDBQueryFilterBuilderWrapsTheBuilder(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	filter := pkg.NewDBQueryFilterBuilder()

	builder := &eloquentfilter.Query{SQL: "select * from posts"}
	got, err := filter.Apply(client.Context(), builder, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	if filter.QueryBuilderWrapper().Builder() != builder {
		t.Fatal("apply must wrap the same builder")
	}
	if got != builder {
		t.Fatal("apply with no request must return the wrapped builder")
	}
}

func TestDBQueryFilterBuilderWrapperSetGet(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	filter := pkg.NewDBQueryFilterBuilder()

	builder := &eloquentfilter.Query{SQL: "select 1"}
	filter.SetQueryBuilderWrapper(eloquentfilter.DbBuilderWrapper{})
	if _, err := filter.Apply(client.Context(), builder, []string{"WhereLike"}, []string{"Where"}); err != nil {
		t.Fatal(err)
	}

	if filter.QueryBuilderWrapper().Builder() != builder {
		t.Fatal("wrapper set/get must return the same builder")
	}
}

func TestIsUsedEloquentFilterReadsEnabled(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	filter := pkg.NewDBQueryFilterBuilder()
	if !filter.IsUsedEloquentFilter() {
		t.Fatal("enabled default is true")
	}

	off := newApp(t, laraveltest.Env(map[string]string{
		"EloquentFilter_ENABLED": "false",
	}))
	offFilter := eloquentfilter.From(off.Context()).NewDBQueryFilterBuilder()
	if offFilter.IsUsedEloquentFilter() {
		t.Fatal("EloquentFilter_ENABLED=false must turn the filter off")
	}
}
