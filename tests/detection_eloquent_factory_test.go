package eloquentfilter_test

import (
	"testing"

	"github.com/mehdi-fathi/eloquent-filter"
)

func TestDetectionEloquentFactoryStoresDetections(t *testing.T) {
	client := newApp(t)
	if eloquentfilter.From(client.Context()) == nil {
		t.Fatal("package service must be installed")
	}

	in := []string{"WhereLike", "Where"}
	factory := eloquentfilter.NewDetectionEloquentFactory(in)
	in[0] = "changed"

	got := factory.Detections()
	if len(got) != 2 || got[0] != "WhereLike" || got[1] != "Where" {
		t.Fatalf("Detections() = %#v, want [WhereLike Where]", got)
	}
}

func TestDetectionEloquentFactoryBuildDetections(t *testing.T) {
	client := newApp(t)
	if eloquentfilter.From(client.Context()) == nil {
		t.Fatal("package service must be installed")
	}

	factory := eloquentfilter.NewDetectionEloquentFactory(eloquentfilter.DefaultDetections())
	model := eloquentfilter.NewFilterModel("User", "users")
	model.SetWhiteListFilter([]string{"*"})
	got, err := factory.BuildDetections("name", map[string]any{"like": "%a%"}, model)
	if err != nil {
		t.Fatal(err)
	}
	if got != "WhereLike" {
		t.Fatalf("BuildDetections() = %q, want WhereLike", got)
	}

	model.SetWhiteListFilter([]string{"email"})
	_, err = factory.BuildDetections("name", "Taylor", model)
	if err == nil {
		t.Fatal("unknown field must fail the whitelist")
	}
}
