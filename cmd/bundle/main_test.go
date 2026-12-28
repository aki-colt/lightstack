package main

import (
	"slices"
	"testing"
)

func TestComponentBoundary(t *testing.T) {
	for _, tc := range []struct {
		choice string
		want   []string
	}{
		{"server", []string{"server"}}, {"client", []string{"desktop", "lightstack"}}, {"both", []string{"server", "desktop", "lightstack"}}, {"bad", nil},
	} {
		if got := programs(tc.choice); !slices.Equal(got, tc.want) {
			t.Fatal(tc.choice, got)
		}
	}
}
