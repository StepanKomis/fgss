// SPDX-License-Identifier: Apache-2.0

package cli_logic

import (
	"bytes"
	"strings"
	"testing"
)

func TestExecute(t *testing.T) {
	cases := []struct {
		name      string
		args      []string
		code      int
		stdoutHas string
		stderrHas string
	}{
		{"no args", nil, exitUsage, "", "Usage:"},
		{"--version", []string{"--version"}, exitOK, "fgss ", ""},
		{"version command", []string{"version"}, exitOK, "fgss ", ""},
		{"-h", []string{"-h"}, exitOK, "", "Usage:"},
		{"--help", []string{"--help"}, exitOK, "", "Usage:"},
		{"help command", []string{"help"}, exitOK, "Usage:", ""},
		{"run -h", []string{"run", "-h"}, exitOK, "", "Usage:"},
		{"run without host", []string{"run"}, exitUsage, "", "run needs <host> and <script>"},
		{"unknown command", []string{"frobnicate"}, exitUsage, "", `unknown command "frobnicate"`},
		{"unknown global option", []string{"--nope", "run"}, exitUsage, "", "Usage:"},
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
