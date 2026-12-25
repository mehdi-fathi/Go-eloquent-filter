package eloquentfilter_test

import (
	"testing"

	"go.laravel.com"
	"go.laravel.com/laraveltest"

	"github.com/mehdi-fathi/eloquent-filter"
)

func TestDefaultConfigMatchesPHP(t *testing.T) {
	client := newApp(t)
	cfg := eloquentfilter.From(client.Context()).Settings()

	if !cfg.Enabled {
		t.Fatal("enabled default is true")
	}
	if !cfg.EnabledCustomDetection {
		t.Fatal("enabled_custom_detection default is true")
	}
	if cfg.MaxLimit != 20 {
		t.Fatalf("max_limit default is 20, got %d", cfg.MaxLimit)
	}
	if cfg.RateLimit.Enabled {
		t.Fatal("rate_limit.enabled default is false")
	}
	if cfg.RateLimit.MaxAttempts != 60 {
		t.Fatalf("rate_limit.max_attempts default is 60, got %d", cfg.RateLimit.MaxAttempts)
	}
	if !cfg.Explain.Enabled {
		t.Fatal("explain.enabled default is true")
	}
	if cfg.RequestSalt != 1234 {
		t.Fatalf("request_salt default is 1234, got %d", cfg.RequestSalt)
	}
	if cfg.Namespace != `App\ModelFilters\` {
		t.Fatalf("namespace default mismatch: %q", cfg.Namespace)
	}
	if got := cfg.FuzzySearch.CharacterVariations["a"]; len(got) != 3 || got[1] != "@" {
		t.Fatalf("fuzzy variations for a mismatch: %#v", got)
	}
}

func TestEnabledCanBeTurnedOffFromEnv(t *testing.T) {
	client := newApp(t, laraveltest.Env(map[string]string{
		"EloquentFilter_ENABLED": "false",
	}))
	cfg := eloquentfilter.From(client.Context()).Settings()
	if cfg.Enabled {
		t.Fatal("EloquentFilter_ENABLED=false must store enabled false")
	}
}

func TestNewCanChangeMaxLimit(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{eloquentfilter.New(func(cfg *eloquentfilter.Config) {
			cfg.MaxLimit = 5
		})},
	})
	cfg := eloquentfilter.From(client.Context()).Settings()
	if cfg.MaxLimit != 5 {
		t.Fatalf("New configure must set max_limit, got %d", cfg.MaxLimit)
	}
}
