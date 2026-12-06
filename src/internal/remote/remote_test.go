// SPDX-License-Identifier: Apache-2.0

package remote

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// stub writes an executable that appends its arguments to log and exits rc.
func stub(t *testing.T, dir, name, log string, rc string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	body := "#!/bin/sh\necho \"" + name + " $*\" >> '" + log + "'\nexit " + rc + "\n"
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func newRunner(scp, ssh string) *Runner {
	return &Runner{SCP: scp, SSH: ssh, Stdin: strings.NewReader(""), Stdout: io.Discard, Stderr: io.Discard}
}

func TestRunUploadsThenExecutes(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	r := newRunner(stub(t, dir, "scp", log, "0"), stub(t, dir, "ssh", log, "0"))

	if err := r.Run(Job{Target: "alice@host", File: "/etc/fgss/scripts/health.sh"}); err != nil {
		t.Fatal(err)
	}

	lines := readLog(t, log)
	if len(lines) != 2 {
		t.Fatalf("want scp then ssh, got %q", lines)
	}
	scpRe := regexp.MustCompile(`^scp /etc/fgss/scripts/health\.sh alice@host:(/tmp/fgss-[0-9a-f]{12}-health\.sh)$`)
	m := scpRe.FindStringSubmatch(lines[0])
	if m == nil {
		t.Fatalf("scp call = %q", lines[0])
	}
	want := "ssh -q alice@host chmod +x '" + m[1] + "' && '" + m[1] + "'; rc=$?; rm -f '" + m[1] + "'; exit $rc"
	if lines[1] != want {
		t.Errorf("ssh call = %q, want %q", lines[1], want)
	}
}

func TestRunQuotesScriptArgs(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	r := newRunner(stub(t, dir, "scp", log, "0"), stub(t, dir, "ssh", log, "0"))

	args := []string{"a b", "it's", "$(id)", ";", "--flag=x y", ""}
	if err := r.Run(Job{Target: "host", File: "x.sh", Args: args}); err != nil {
		t.Fatal(err)
	}

	ssh := readLog(t, log)[1]
	want := ` 'a b' 'it'\''s' '$(id)' ';' '--flag=x y' ''; rc=$?`
	if !strings.Contains(ssh, want) {
		t.Errorf("ssh call = %q, want it to contain %q", ssh, want)
	}
}

func TestRunUsesUniqueRemotePath(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	r := newRunner(stub(t, dir, "scp", log, "0"), stub(t, dir, "ssh", log, "0"))

	for i := 0; i < 2; i++ {
		if err := r.Run(Job{Target: "host", File: "my script;x.sh"}); err != nil {
			t.Fatal(err)
		}
	}
	lines := readLog(t, log)
	if lines[0] == lines[2] {
		t.Errorf("two runs reused the same remote path: %q", lines[0])
	}
	if !strings.HasSuffix(lines[0], "-my_script_x.sh") {
		t.Errorf("unsafe characters must be replaced in the remote name: %q", lines[0])
	}
}

func TestShellQuote(t *testing.T) {
	cases := map[string]string{
		"plain":  `'plain'`,
		"a b":    `'a b'`,
		"it's":   `'it'\''s'`,
		"$(id)":  `'$(id)'`,
		"a;b":    `'a;b'`,
		"":       `''`,
		"`x`":    "'`x`'",
		"a\\b\n": "'a\\b\n'",
	}
	for in, want := range cases {
		if got := shellQuote(in); got != want {
			t.Errorf("shellQuote(%q) = %q, want %q", in, got, want)
		}
	}
}

func readLog(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

func TestRunStopsWhenUploadFails(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	r := newRunner(stub(t, dir, "scp", log, "1"), stub(t, dir, "ssh", log, "0"))

	err := r.Run(Job{Target: "host", File: "x.sh"})
	if err == nil || err.Error() != "upload failed" {
		t.Fatalf("want \"upload failed\", got %v", err)
	}
	if b, _ := os.ReadFile(log); strings.Contains(string(b), "ssh ") {
		t.Errorf("ssh must not run after a failed upload: %q", b)
	}
}

func TestRunHidesToolErrors(t *testing.T) {
	cases := []struct{ scp, ssh, want string }{
		{"255", "0", "could not connect to the server"},
		{"0", "255", "connection to the server was lost during script execution"},
		{"0", "3", "script exited with status 3"},
	}
	for _, c := range cases {
		dir := t.TempDir()
		log := filepath.Join(dir, "log")
		r := newRunner(stub(t, dir, "scp", log, c.scp), stub(t, dir, "ssh", log, c.ssh))
		err := r.Run(Job{Target: "host", File: "x.sh"})
		if err == nil || err.Error() != c.want {
			t.Errorf("scp=%s ssh=%s: got %v, want %q", c.scp, c.ssh, err, c.want)
		}
	}
}

func TestRunConfigOptions(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	r := newRunner(stub(t, dir, "scp", log, "0"), stub(t, dir, "ssh", log, "0"))
	r.SSHOpts = []string{"-o", "ConnectTimeout=3"}
	r.SCPOpts = []string{"-o", "ConnectTimeout=4"}
	r.TmpDir = "/var/tmp"
	r.Keep = true

	if err := r.Run(Job{Target: "host", File: "x.sh"}); err != nil {
		t.Fatal(err)
	}
	lines := readLog(t, log)
	if !regexp.MustCompile(`^scp -o ConnectTimeout=4 x\.sh host:/var/tmp/fgss-[0-9a-f]{12}-x\.sh$`).MatchString(lines[0]) {
		t.Errorf("scp call = %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "ssh -o ConnectTimeout=3 -q host chmod +x ") || strings.Contains(lines[1], "rm -f") {
		t.Errorf("ssh call = %q", lines[1])
	}
}

func TestRunPassesHostOptions(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	r := newRunner(stub(t, dir, "scp", log, "0"), stub(t, dir, "ssh", log, "0"))
	r.SSHOpts = []string{"-o", "ConnectTimeout=5"}

	if err := r.Run(Job{Target: "10.0.0.1", File: "/x/health.sh", Opts: []string{"-o", "Port=2222"}}); err != nil {
		t.Fatal(err)
	}
	lines := readLog(t, log)
	if !strings.HasPrefix(lines[0], "scp -o Port=2222 /x/health.sh 10.0.0.1:") {
		t.Errorf("scp: %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "ssh -o ConnectTimeout=5 -o Port=2222 -q 10.0.0.1 ") {
		t.Errorf("ssh: %q", lines[1])
	}
}
