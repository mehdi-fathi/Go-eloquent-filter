package eloquentfilter_test

import (
	"testing"

	"github.com/mehdi-fathi/eloquent-filter"
)

func TestDBBuilderQueryByConditionNameAndBuild(t *testing.T) {
	client := newApp(t)
	if eloquentfilter.From(client.Context()) == nil {
		t.Fatal("package service must be installed")
	}

	mapper := eloquentfilter.DBBuilderQueryByCondition{}
	if mapper.Name() != "DbBuilder" {
		t.Fatalf("Name() = %q, want DbBuilder", mapper.Name())
	}

	cases := []struct {
		in, want string
	}{
		{"Where", "Where"},
		{"WhereLike", "WhereLike"},
		{"WhereBetween", "WhereBetween"},
		{"WhereByOpt", "WhereByOpt"},
		{"WhereDate", "WhereDate"},
		{"WhereDoesntHave", "WhereDoesntHave"},
		{"WhereHas", "WhereHas"},
		{"WhereIn", "WhereIn"},
		{"WhereOr", "WhereOr"},
		{"WhereNull", "WhereNull"},
		{"WhereNotNull", "WhereNotNull"},
		{"Special", "Special"},
		{"Fuzzy", "Fuzzy"},
		{"WhereCustom", "WhereCustom"},
		{"SomethingCustom", "SomethingCustom"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := mapper.Build(tc.in); got != tc.want {
			t.Errorf("Build(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
