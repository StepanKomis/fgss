// SPDX-License-Identifier: Apache-2.0

package cli_logic

import (
	"bytes"
	"github.com/StepanKomis/fgss/src/internal/cli/exit"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecute(t *testing.T) {
	t.Setenv("FGSS_LOG_DIR", t.TempDir())
	cases := []struct {
		name      string
		args      []string
		code      int
		stdoutHas string
		stderrHas string
	}{
		{"no args", nil, exit.Usage, "", "Usage:"},
		{"--version", []string{"--version"}, exit.OK, "fgss ", ""},
		{"version command", []string{"version"}, exit.OK, "fgss ", ""},
		{"-h", []string{"-h"}, exit.OK, "", "Usage:"},
		{"--help", []string{"--help"}, exit.OK, "", "Usage:"},
		{"help command", []string{"help"}, exit.OK, "Usage:", ""},
		{"run -h", []string{"run", "-h"}, exit.OK, "", "Usage:"},
		{"run without host", []string{"run"}, exit.Usage, "", "run needs <host> and <script>"},
		{"unknown command", []string{"frobnicate"}, exit.Usage, "", `unknown command "frobnicate"`},
		{"unknown global option", []string{"--nope", "run"}, exit.Usage, "", "Usage:"},
	}
	for _, c := range cases {
		var out, errb bytes.Buffer
		if code := Execute(c.args, &out, &errb); code != c.code {
			t.Errorf("%s: exit %d, want %d (stderr %q)", c.name, code, c.code, errb.String())
		}
		if !strings.Contains(out.String(), c.stdoutHas) {
			t.Errorf("%s: stdout %q lacks %q", c.name, out.String(), c.stdoutHas)
		}
		if !strings.Contains(errb.String(), c.stderrHas) {
			t.Errorf("%s: stderr %q lacks %q", c.name, errb.String(), c.stderrHas)
		}
	}
}

func TestExecuteLogsOutputAndErrors(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FGSS_LOG_DIR", dir)

	var out, errb bytes.Buffer
	if code := Execute([]string{"frobnicate"}, &out, &errb); code != exit.Usage {
		t.Fatalf("exit %d", code)
	}
	all, _ := os.ReadFile(filepath.Join(dir, "all.log"))
	errs, _ := os.ReadFile(filepath.Join(dir, "error.log"))
	for _, want := range []string{"start", "unknown command", "Usage:", "exit"} {
		if !strings.Contains(string(all), want) {
			t.Errorf("all.log lacks %q:\n%s", want, all)
		}
	}
	if !strings.Contains(string(errs), "unknown command") {
		t.Errorf("error.log = %q", errs)
	}
}

func TestVerbose(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FGSS_LOG_DIR", dir)

	var out, errb bytes.Buffer
	if code := Execute([]string{"--verbose", "version"}, &out, &errb); code != exit.OK {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(errb.String(), "verbose enabled") {
		t.Errorf("verbose must echo log records on stderr, got %q", errb.String())
	}
	if strings.Contains(errb.String(), "output") {
		t.Errorf("output records must not be echoed: %q", errb.String())
	}
	all, _ := os.ReadFile(filepath.Join(dir, "all.log"))
	if !strings.Contains(string(all), "level=DEBUG") {
		t.Errorf("all.log lacks debug records: %s", all)
	}

	// Without the flag nothing extra reaches the terminal.
	errb.Reset()
	Execute([]string{"version"}, &out, &errb)
	if errb.Len() != 0 {
		t.Errorf("stderr = %q", errb.String())
	}
}

func TestConfigCommand(t *testing.T) {
	t.Setenv("FGSS_LOG_DIR", t.TempDir())
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	if err := os.MkdirAll(filepath.Join(xdg, "fgss"), 0o755); err != nil {
		t.Fatal(err)
	}
	conf := filepath.Join(xdg, "fgss", "fgss.conf")
	if err := os.WriteFile(conf, []byte("keep_remote_file = true\nbogus = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errb bytes.Buffer
	if code := Execute([]string{"config"}, &out, &errb); code != exit.OK {
		t.Fatalf("exit %d, stderr %q", code, errb.String())
	}
	if !strings.Contains(out.String(), "keep_remote_file = true") || !strings.Contains(out.String(), conf) {
		t.Errorf("stdout = %q", out.String())
	}
	if !strings.Contains(errb.String(), "warning: config:") || !strings.Contains(errb.String(), "bogus") {
		t.Errorf("stderr = %q", errb.String())
	}

	out.Reset()
	errb.Reset()
	if code := Execute([]string{"config", "--example"}, &out, &errb); code != exit.OK || !strings.Contains(out.String(), "#host_matching = true") {
		t.Errorf("--example: exit %d, stdout %q", code, out.String())
	}
}
