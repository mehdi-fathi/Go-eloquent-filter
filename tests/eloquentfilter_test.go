package eloquentfilter_test

import (
	"testing"

	"github.com/mehdi-fathi/eloquent-filter"
)

func TestPackageInstallsTheService(t *testing.T) {
	client := newApp(t)

	pkg := eloquentfilter.From(client.Context())
	if pkg == nil {
		t.Fatal("From returned nil; Register must install the package service")
	}
}

func TestNewReturnsThePackage(t *testing.T) {
	if eloquentfilter.New() == nil {
		t.Fatal("New returned nil")
	}
}
