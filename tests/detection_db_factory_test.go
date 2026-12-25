package eloquentfilter_test

import (
	"testing"

	"github.com/mehdi-fathi/eloquent-filter"
)

func TestDetectionDbFactoryStoresDetections(t *testing.T) {
	client := newApp(t)
	if eloquentfilter.From(client.Context()) == nil {
		t.Fatal("package service must be installed")
	}

	in := []string{"WhereLike", "Where"}
	factory := eloquentfilter.NewDetectionDbFactory(in)
	in[0] = "changed"

	got := factory.Detections()
	if len(got) != 2 || got[0] != "WhereLike" || got[1] != "Where" {
		t.Fatalf("Detections() = %#v, want [WhereLike Where]", got)
	}

	got[0] = "mutated"
	again := factory.Detections()
	if again[0] != "WhereLike" {
		t.Fatalf("Detections() leaked the stored slice: %#v", again)
	}
}

func TestDetectionDbFactoryBuildDetections(t *testing.T) {
	client := newApp(t)
	if eloquentfilter.From(client.Context()) == nil {
		t.Fatal("package service must be installed")
	}

	factory := eloquentfilter.NewDetectionDbFactory(eloquentfilter.DefaultDetections())
	if got := factory.BuildDetections("name", map[string]any{"like": "%a%"}); got != "WhereLike" {
		t.Fatalf("BuildDetections() = %q, want WhereLike", got)
	}
	if got := factory.BuildDetections("email", "a@b.c"); got != "Where" {
		t.Fatalf("BuildDetections() = %q, want Where", got)
	}
}
