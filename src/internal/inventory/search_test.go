// SPDX-License-Identifier: Apache-2.0

package inventory

import (
	"reflect"
	"testing"
)

func aliases(hs []Host) []string {
	var a []string
	for _, h := range hs {
		a = append(a, h.Alias)
	}
	return a
}

var sample = []Host{
	{Alias: "db-prod", HostName: "10.0.0.1", User: "root"},
	{Alias: "web-prod", HostName: "web.example.com", User: "deploy"},
	{Alias: "web", HostName: "1.1.1.1", User: ""},
	{Alias: "web-staging", HostName: "stg.example.com", User: "deploy"},
}

func TestSearch(t *testing.T) {
	tests := []struct {
		q    string
		want []string
	}{
		{"", []string{"db-prod", "web-prod", "web", "web-staging"}},
		{"web", []string{"web", "web-prod", "web-staging"}},
		{"PROD", []string{"db-prod", "web-prod"}},
		{"web prod", []string{"web-prod"}},
		{"example", []string{"web-prod", "web-staging"}}, // hostname only
		{"zzz", nil},
	}
	for _, tt := range tests {
		if got := aliases(Search(sample, tt.q)); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Search(%q) = %v, want %v", tt.q, got, tt.want)
		}
	}
}

func TestResolve(t *testing.T) {
	tests := []struct {
		arg    string
		target string
		ok     bool
	}{
		{"web", "web", true},             // exact alias wins over web-*
		{"user@host", "user@host", true}, // never rewritten
		{"stag", "web-staging", true},    // unique partial
		{"prod", "", false},              // ambiguous
		{"unknown.example.org", "unknown.example.org", true},
	}
	for _, tt := range tests {
		target, _, ok := Resolve(sample, tt.arg)
		if target != tt.target || ok != tt.ok {
			t.Errorf("Resolve(%q) = %q, %v; want %q, %v", tt.arg, target, ok, tt.target, tt.ok)
		}
	}
}
