package eloquentfilter_test

import (
	"testing"

	"github.com/mehdi-fathi/eloquent-filter"
)

func TestDbBuilderWrapperReturnsTheSameBuilder(t *testing.T) {
	client := newApp(t)
	if eloquentfilter.From(client.Context()) == nil {
		t.Fatal("package service must be installed")
	}

	builder := &eloquentfilter.Query{SQL: "select * from posts"}
	wrapper := eloquentfilter.NewDbBuilderWrapper(builder)
	if wrapper.Builder() != builder {
		t.Fatal("Builder() must return the same builder the wrapper was given")
	}
}

func TestDBQueryFilterBuilderApplyUsesDbBuilderWrapper(t *testing.T) {
	client := newApp(t)
	pkg := eloquentfilter.From(client.Context())
	filter := pkg.NewDBQueryFilterBuilder()

	builder := &eloquentfilter.Query{SQL: "select 1"}
	if _, err := filter.Apply(client.Context(), builder, nil, nil); err != nil {
		t.Fatal(err)
	}

	if filter.QueryBuilderWrapper().Builder() != builder {
		t.Fatal("Apply must wrap through DbBuilderWrapper")
	}
}
