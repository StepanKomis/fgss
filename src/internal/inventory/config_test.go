// SPDX-License-Identifier: Apache-2.0

package inventory

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadFile(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "extra.conf"), "Host extra-db\n  HostName 10.0.0.9\n")
	write(t, filepath.Join(dir, "config"), `# comment
Include extra.conf

Host web-prod web-staging
  HostName=web.example.com
  User deploy

Host *
  User nobody

Host !bad ?x
  HostName ignored

Host web-prod
  HostName other.example.com
`)
	hosts, err := LoadFile(filepath.Join(dir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	want := []Host{
		{Alias: "extra-db", Names: []string{"extra-db"}, HostName: "10.0.0.9"},
		{Alias: "web-prod", Names: []string{"web-prod", "web-staging"}, HostName: "web.example.com", User: "deploy"},
		{Alias: "web-staging", Names: []string{"web-prod", "web-staging"}, HostName: "web.example.com", User: "deploy"},
	}
	if !reflect.DeepEqual(hosts, want) {
		t.Fatalf("got %+v, want %+v", hosts, want)
	}
}

func TestLoadFileMissing(t *testing.T) {
	hosts, err := LoadFile(filepath.Join(t.TempDir(), "nope"))
	if err != nil || len(hosts) != 0 {
		t.Fatalf("got %v, %v", hosts, err)
	}
}
