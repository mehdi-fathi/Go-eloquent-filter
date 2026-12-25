package eloquentfilter_test

import (
	"testing"

	"go.laravel.com"
	"go.laravel.com/laraveltest"

	"github.com/mehdi-fathi/eloquent-filter"
)

func newApp(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{eloquentfilter.New()},
	}, with...)
}

func newAppWithConfig(t testing.TB, configure func(cfg *eloquentfilter.Config)) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{eloquentfilter.New(configure)},
	})
}
