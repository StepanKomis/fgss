// SPDX-License-Identifier: Apache-2.0

package inventory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKeyName(t *testing.T) {
	for in, want := range map[string]string{
		"~/.ssh/id_ed25519":   "id_ed25519",
		"/k/deploy.pem":       "deploy",
		"~/.ssh/my key (old)": "my_key__old_",
	} {
		if got := KeyName(in); got != want {
			t.Errorf("KeyName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFormatHost(t *testing.T) {
	got := FormatHost(Host{Alias: "web1", HostName: "web1.example.com", Port: "2222", User: "deploy"}, "deploy_ed", []string{"staging"})
	want := "[host web1]\nhostname = web1.example.com\nport     = 2222\nuser     = deploy\nkey      = deploy_ed\ngroups   = staging\n"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestSSHConfigExtraFields(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "c"), "Host web1\n  HostName 192.0.2.1\n  Port 2222\n  IdentityFile ~/.ssh/a\n  IdentityFile ~/.ssh/b\nHost web2\n  ProxyJump web1\n")
	hosts, _ := LoadFile(filepath.Join(dir, "c"))
	if hosts[0].Port != "2222" || hosts[0].IdentityFile != "~/.ssh/a" || hosts[0].Jump != "" {
		t.Fatalf("%+v", hosts[0])
	}
	if hosts[1].Jump != "web1" {
		t.Fatalf("%+v", hosts[1])
	}
}

func TestAppendAndRemove(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "hosts.inv")
	if err := AppendHosts(p, []string{"[host a]\nhostname = a.example.com\n"}); err != nil {
		t.Fatal(err)
	}
	if err := AppendHosts(p, []string{"# about b\n[host b]\nport = 22\n", "[host c]\nuser = x\n"}); err != nil {
		t.Fatal(err)
	}
	names, _ := HostNames(p)
	if len(names) != 3 || !names["b"] {
		t.Fatalf("%v", names)
	}
	ok, err := RemoveHost(p, "b")
	if !ok || err != nil {
		t.Fatal(ok, err)
	}
	data, _ := os.ReadFile(p)
	want := "[host a]\nhostname = a.example.com\n\n[host c]\nuser = x\n"
	if string(data) != want {
		t.Fatalf("got %q", data)
	}
	if ok, _ := RemoveHost(p, "nope"); ok {
		t.Fatal("removed a host that is not there")
	}
	if st, _ := os.Stat(p); st.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", st.Mode())
	}
	last, _ := RemoveHost(p, "c")
	data, _ = os.ReadFile(p)
	if !last || strings.Contains(string(data), "[host c]") {
		t.Fatalf("%q", data)
	}
}

func TestLabel(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "c"), "Host web4 web4.example.com\n  HostName web4.example.com\n  User root\nHost solo\n  HostName 192.0.2.1\n")
	hosts, _ := LoadFile(filepath.Join(dir, "c"))
	if got := hosts[1].Label() + " " + hosts[1].Dest(); got != "web4/web4.example.com web4.example.com" {
		t.Fatal(got)
	}
	if hosts[0].Label() != "solo" {
		t.Fatal(hosts[0].Label())
	}
}
