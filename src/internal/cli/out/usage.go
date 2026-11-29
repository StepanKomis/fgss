// SPDX-License-Identifier: Apache-2.0

package cli_out

import (
	"flag"
	"fmt"
	"io"

	"github.com/StepanKomis/fgss/src/internal/cli/out/logging"
	"github.com/StepanKomis/fgss/src/internal/plugin"
)

func Usage(w io.Writer) {
	fmt.Fprintf(w, `Usage:
  fgss [options] run [run-options] <host> <script|path> [script-args...]
  fgss hosts [query...]
  fgss plugins
  fgss completion <bash|zsh|fish>
  fgss version

  <host>     user@host, an ssh alias from ~/.ssh/config, or a part of one
             alias (must match exactly one host; see "fgss hosts <part>")
  <script>   a path, or a name resolved in %s as <name> or <name>.sh
  script-args are passed to the script unchanged, flags included.

Logs (all.log, error.log) are written per user to %s.

Options:
  -h, --help   show this help
  --version    print the version
  --verbose    enable verbose output
`, plugin.Dir(), logDir())
}

// NewFlagSet returns a FlagSet that stops at the first non-flag argument and
// reports errors to w instead of exiting.
func NewFlagSet(name string, w io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(w)
	fs.Usage = func() { Usage(w) }
	return fs
}

// logDir is where this user's logs go; it is only shown in help, so a lookup
// failure just prints a placeholder.
func logDir() string {
	d, err := logging.Dir()
	if err != nil {
		return "/var/log/fgss/<user>"
	}
	return d
}
