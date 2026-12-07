// SPDX-License-Identifier: Apache-2.0

package add

import (
	"bytes"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setup(t *testing.T, inv string) (invPath, conf string) {
	t.Helper()
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	invPath = filepath.Join(d, "hosts.inv")
	t.Setenv("FGSS_INVENTORY", invPath)
	if inv != "" {
		if err := os.WriteFile(invPath, []byte(inv), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return invPath, filepath.Join(d, "fgss", "fgss.conf")
}

func run(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	code := Run(args, strings.NewReader(stdin), &out, &errb, log)
	return code, out.String(), errb.String()
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestInteractive(t *testing.T) {
	inv, conf := setup(t, "[host web1]\nhostname = 192.0.2.1\n")
	// name, address (empty -> asked again), address, port, user, key path,
	// jump, groups, confirm
	in := "web1\nweb9\n\n192.0.2.9\n2222\ndeploy\n/keys/id_ed25519\n\n web, @prod \n\n"
	code, out, _ := run(t, in)
	if code != 0 {
		t.Fatalf("code %d\n%s", code, out)
	}
	for _, want := range []string{"is already in hosts.inv", "required", "added: web9"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	got := read(t, inv)
	for _, want := range []string{"[host web9]", "hostname = 192.0.2.9", "port     = 2222",
		"user     = deploy", "key      = id_ed25519", "groups   = web, prod"} {
		if !strings.Contains(got, want) {
			t.Errorf("hosts.inv lacks %q:\n%s", want, got)
		}
	}
	if c := read(t, conf); !strings.Contains(c, "key.id_ed25519") || !strings.Contains(c, "/keys/id_ed25519") {
		t.Errorf("fgss.conf lacks the key:\n%s", c)
	}
}

func TestDefaultPortOmitted(t *testing.T) {
	inv, _ := setup(t, "")
	if code, out, _ := run(t, "web9\n192.0.2.9\n\n\n\n\n\n\n"); code != 0 {
		t.Fatalf("code %d\n%s", code, out)
	}
	if got := read(t, inv); strings.Contains(got, "port") {
		t.Errorf("default port written:\n%s", got)
	}
}

func TestBadPortAsksAgain(t *testing.T) {
	inv, _ := setup(t, "")
	run(t, "web9\n192.0.2.9\nabc\n70000\n22022\n\n\n\n\n\n")
	if got := read(t, inv); !strings.Contains(got, "port     = 22022") {
		t.Errorf("port not taken:\n%s", got)
	}
}

func TestDeclineWritesNothing(t *testing.T) {
	inv, _ := setup(t, "")
	code, _, errs := run(t, "web9\n192.0.2.9\n\n\n\n\n\nn\n")
	if code == 0 || !strings.Contains(errs, "aborted") {
		t.Errorf("code %d, stderr %q", code, errs)
	}
	if _, err := os.Stat(inv); err == nil {
		t.Error("hosts.inv was created")
	}
}

func TestEOFAborts(t *testing.T) {
	inv, _ := setup(t, "")
	if code, _, _ := run(t, "web9\n"); code == 0 {
		t.Error("EOF should fail")
	}
	if _, err := os.Stat(inv); err == nil {
		t.Error("hosts.inv was created")
	}
}

func TestBatch(t *testing.T) {
	inv, _ := setup(t, "")
	code, out, _ := run(t, "", "--address", "192.0.2.9", "--user", "deploy",
		"--jump", "web1", "--group", "web,@prod", "web9")
	if code != 0 {
		t.Fatalf("code %d\n%s", code, out)
	}
	if strings.Contains(out, "?") || strings.Contains(out, ": ") && strings.Contains(out, "Port") {
		t.Errorf("batch mode prompted:\n%s", out)
	}
	got := read(t, inv)
	for _, want := range []string{"[host web9]", "jump     = web1", "groups   = web, prod"} {
		if !strings.Contains(got, want) {
			t.Errorf("hosts.inv lacks %q:\n%s", want, got)
		}
	}
}

func TestBatchDuplicate(t *testing.T) {
	setup(t, "[host web9]\nhostname = 192.0.2.9\n")
	if code, _, _ := run(t, "", "--address", "192.0.2.10", "web9"); code == 0 {
		t.Error("duplicate alias accepted")
	}
}
