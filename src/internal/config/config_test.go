// SPDX-License-Identifier: Apache-2.0

package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestExampleParsesCleanAndEqualsDefaults(t *testing.T) {
	cfg, warns := Parse(strings.NewReader(Example), Default())
	if len(warns) != 0 {
		t.Fatalf("example has warnings: %v", warns)
	}
	if !reflect.DeepEqual(cfg, Default()) {
		t.Errorf("example changes the defaults: %+v", cfg)
	}
}

// Every option must be documented in the example, commented out.
func TestExampleDocumentsEveryOption(t *testing.T) {
	for _, key := range []string{"verbose", "log_level", "ssh_options", "scp_options", "remote_tmp_dir", "keep_remote_file", "host_matching"} {
		if !strings.Contains(Example, "\n#"+key+" =") {
			t.Errorf("example does not document %q", key)
		}
	}
}

// Uncommenting every line of the example must also parse without warnings.
func TestExampleUncommented(t *testing.T) {
	var b strings.Builder
	for _, l := range strings.Split(Example, "\n") {
		for _, k := range []string{"verbose", "log_level", "ssh_options", "scp_options", "remote_tmp_dir", "keep_remote_file", "host_matching"} {
			if strings.HasPrefix(l, "#"+k+" =") {
				l = l[1:]
			}
		}
		b.WriteString(l + "\n")
	}
	if _, warns := Parse(strings.NewReader(b.String()), Default()); len(warns) != 0 {
		t.Errorf("uncommented example has warnings: %v", warns)
	}
}

func TestParse(t *testing.T) {
	in := `
# comment
Verbose = yes   # trailing comment
log_level = "warn"
ssh_options = -o ConnectTimeout=10 -o Foo=a#b
scp_options = '-o ConnectTimeout=5'
remote_tmp_dir = /var/tmp/
keep_remote_file = 1
host_matching = off
`
	cfg, warns := Parse(strings.NewReader(in), Default())
	if len(warns) != 0 {
		t.Fatalf("warnings: %v", warns)
	}
	want := Config{
		Verbose:        true,
		LogLevel:       slog.LevelWarn,
		SSHOptions:     []string{"-o", "ConnectTimeout=10", "-o", "Foo=a#b"},
		SCPOptions:     []string{"-o", "ConnectTimeout=5"},
		RemoteTmpDir:   "/var/tmp",
		KeepRemoteFile: true,
		HostMatching:   false,
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("got %+v\nwant %+v", cfg, want)
	}
}

func TestParseWarnings(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"unknown", "colour = red", "1: colour: unknown option"},
		{"bad bool", "\nverbose = maybe", "2: verbose: invalid value"},
		{"bad level", "log_level = loud", "1: log_level: invalid value"},
		{"relative dir", "remote_tmp_dir = tmp", "1: remote_tmp_dir: invalid value"},
		{"dotdot dir", "remote_tmp_dir = /tmp/../etc", "invalid value"},
		{"unsafe dir", "remote_tmp_dir = /tmp/a b", "invalid value"},
		{"quote in dir", "remote_tmp_dir = /tmp/a'b", "invalid value"},
		{"no equals", "verbose", "1: expected key = value"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg, warns := Parse(strings.NewReader(c.in), Default())
			if len(warns) != 1 || !strings.Contains(warns[0].Error(), c.want) {
				t.Fatalf("warnings = %v, want one containing %q", warns, c.want)
			}
			if !reflect.DeepEqual(cfg, Default()) {
				t.Errorf("bad line changed the config: %+v", cfg)
			}
		})
	}
}

func TestParseGoodLinesSurviveBadOnes(t *testing.T) {
	cfg, warns := Parse(strings.NewReader("bogus = 1\nkeep_remote_file = true\n"), Default())
	if len(warns) != 1 || !cfg.KeepRemoteFile {
		t.Errorf("cfg = %+v, warns = %v", cfg, warns)
	}
}

func write(t *testing.T, path, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadUserOverridesSystem(t *testing.T) {
	dir := t.TempDir()
	systemPath = filepath.Join(dir, "etc", "fgss.conf")
	t.Cleanup(func() { systemPath = SystemPath })
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "xdg"))

	write(t, systemPath, "remote_tmp_dir = /var/tmp\nhost_matching = false\n")
	write(t, filepath.Join(dir, "xdg", "fgss", "fgss.conf"), "host_matching = true\nbad line\n")

	res := Load()
	if len(res.Files) != 2 {
		t.Errorf("files = %v", res.Files)
	}
	if res.Config.RemoteTmpDir != "/var/tmp" || !res.Config.HostMatching {
		t.Errorf("config = %+v", res.Config)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0].Error(), "fgss.conf:2:") {
		t.Errorf("warnings = %v", res.Warnings)
	}
}

func TestLoadMissingFiles(t *testing.T) {
	dir := t.TempDir()
	systemPath = filepath.Join(dir, "none")
	t.Cleanup(func() { systemPath = SystemPath })
	t.Setenv("XDG_CONFIG_HOME", dir)

	res := Load()
	if len(res.Files) != 0 || len(res.Warnings) != 0 || !reflect.DeepEqual(res.Config, Default()) {
		t.Errorf("res = %+v", res)
	}
}

func TestFormatRoundTrip(t *testing.T) {
	c := Default()
	c.SSHOptions = []string{"-o", "ConnectTimeout=3"}
	c.LogLevel = slog.LevelError
	got, warns := Parse(strings.NewReader(c.Format()), Default())
	if len(warns) != 0 || !reflect.DeepEqual(got, c) {
		t.Errorf("round trip: got %+v, warns %v", got, warns)
	}
}

func TestEnsureKeys(t *testing.T) {
	p := filepath.Join(t.TempDir(), "fgss.conf")
	if err := os.WriteFile(p, []byte("key.old = /x\nverbose = true"), 0o600); err != nil {
		t.Fatal(err)
	}
	added, err := EnsureKeys(p, map[string]string{"old": "/changed", "new": "~/.ssh/new"})
	if err != nil || len(added) != 1 || added[0] != "new" {
		t.Fatalf("%v %v", added, err)
	}
	data, _ := os.ReadFile(p)
	if string(data) != "key.old = /x\nverbose = true\nkey.new = ~/.ssh/new\n" {
		t.Fatalf("%q", data)
	}
}
