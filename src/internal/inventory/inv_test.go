// SPDX-License-Identifier: Apache-2.0

package inventory

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const sampleInv = `
[group staging]
key  = deploy_ed
desc = ignored
mutable = true

[group other]
port = 2200

[host web1]
address = 192.168.1.10
port    = 2222
user    = root
groups  = staging, other

[host web2]
address = 192.168.1.11
jump    = web1
groups  = staging
user    = pi

[host alias-only]
ssh_alias = foo
groups = other

[unknown thing]
x = y
`

func load(t *testing.T) Inventory {
	t.Helper()
	hosts, groups, err := ParseInv(strings.NewReader(sampleInv))
	if err != nil {
		t.Fatal(err)
	}
	return Merge(Inventory{}, hosts, groups)
}

func TestParseInvMergesGroupDefaults(t *testing.T) {
	inv := load(t)
	web1, _ := inv.find("web1")
	if web1.Key != "deploy_ed" || web1.Port != "2222" { // own port beats group "other"
		t.Fatalf("%+v", web1)
	}
	web2, _ := inv.find("web2")
	if web2.Port != "2200" && web2.Port != "" { // web2 is not in "other"
		t.Fatalf("%+v", web2)
	}
}

func TestConn(t *testing.T) {
	inv := load(t)
	keys := map[string]string{"deploy_ed": "/k/deploy"}

	c, err := inv.Conn("web1", keys)
	if err != nil {
		t.Fatal(err)
	}
	want := Conn{Dest: "192.168.1.10", Opts: []string{"-o", "Port=2222", "-o", "User=root",
		"-i", "/k/deploy", "-o", "IdentitiesOnly=yes"}}
	if !reflect.DeepEqual(c, want) {
		t.Fatalf("got %+v, want %+v", c, want)
	}

	c, _ = inv.Conn("web2", keys)
	if !reflect.DeepEqual(c.Opts[len(c.Opts)-2:], []string{"-o", "ProxyJump=root@192.168.1.10:2222"}) {
		t.Fatalf("jump not expanded: %+v", c)
	}

	if c, _ := inv.Conn("alias-only", keys); c.Dest != "foo" || len(c.Opts) != 0 {
		t.Fatalf("ssh_alias: %+v", c)
	}
	if c, _ := inv.Conn("not-in-inventory", keys); c.Dest != "not-in-inventory" || len(c.Opts) != 0 {
		t.Fatalf("plain host: %+v", c)
	}
	if _, err := inv.Conn("web1", nil); err == nil {
		t.Fatal("undefined key must be an error")
	}
}

func TestExpand(t *testing.T) {
	inv := load(t)
	got, err := inv.Expand("@staging")
	if err != nil || !reflect.DeepEqual(got, []string{"web1", "web2"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	if all, _ := inv.Expand("@all"); len(all) != 3 {
		t.Fatalf("@all: %v", all)
	}
	if _, err := inv.Expand("@nope"); err == nil || !strings.Contains(err.Error(), "@staging") {
		t.Fatalf("unknown group error should list groups: %v", err)
	}
}

func TestParseInvErrors(t *testing.T) {
	for _, in := range []string{
		"[host a]\nport = x\n",
		"[host a]\n[host a]\n",
		"[group all]\n",
		"[host a\n",
	} {
		if _, _, err := ParseInv(strings.NewReader(in)); err == nil {
			t.Errorf("want error for %q", in)
		}
	}
}

func TestConnPrefersSSHConfigAlias(t *testing.T) {
	hosts, groups, _ := ParseInv(strings.NewReader("[host web1]\naddress = 1.2.3.4\n"))
	inv := Merge(Inventory{Hosts: []Host{{Alias: "web1", HostName: "web1.example.com", User: "root"}}}, hosts, groups)
	c, _ := inv.Conn("web1", nil)
	if c.Dest != "web1" || len(c.Opts) != 0 {
		t.Fatalf("%+v", c)
	}
}

func TestLoadInventoryUsesOnlyHostsInv(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "ssh"), "Host from-ssh\n  HostName 192.0.2.1\n")
	t.Setenv("FGSS_SSH_CONFIG", filepath.Join(dir, "ssh"))
	t.Setenv("FGSS_INVENTORY", filepath.Join(dir, "hosts.inv"))

	inv, err := LoadInventory() // no hosts.inv yet: ssh config fallback
	if err != nil || len(inv.Hosts) != 1 || inv.Hosts[0].Alias != "from-ssh" {
		t.Fatalf("%+v %v", inv, err)
	}
	write(t, filepath.Join(dir, "hosts.inv"), "[host only-inv]\nhostname = 192.0.2.2\n")
	inv, err = LoadInventory()
	if err != nil || len(inv.Hosts) != 1 || inv.Hosts[0].Alias != "only-inv" {
		t.Fatalf("ssh config must not be mixed in: %+v %v", inv, err)
	}
}

func TestParseInvLinksAliases(t *testing.T) {
	const inv = `
[host web1]
hostname = web1.example.com
user = root
groups = a, b

[host web1.example.com]
hostname = web1.example.com
user = root
groups = a, b

[host db]
hostname = web1.example.com
user = root
groups = a
`
	hosts, _, err := ParseInv(strings.NewReader(inv))
	if err != nil {
		t.Fatal(err)
	}
	if got := hosts[0].Label(); got != "web1/web1.example.com" {
		t.Fatalf("web1 label %q", got)
	}
	if hosts[1].Label() != hosts[0].Label() {
		t.Fatalf("web1.example.com label %q", hosts[1].Label())
	}
	if got := hosts[2].Label(); got != "db" {
		t.Fatalf("db label %q", got)
	}
}
