// SPDX-License-Identifier: Apache-2.0

package cli_out

import (
	"flag"
	"fmt"
	"io"

	"github.com/StepanKomis/fgss/src/internal/plugin"
)

func Usage(w io.Writer) {
	fmt.Fprintf(w, `Usage:
  fgss [options] run [run-options] <host> <script|path> [script-args...]
  fgss version

  <host>     user@host or an ssh alias from ~/.ssh/config
  <script>   a path, or a name resolved in %s as <name> or <name>.sh
  script-args are passed to the script unchanged, flags included.

Options:
  -h, --help   show this help
  --version    print the version
  --verbose    enable verbose output
`, plugin.Dir())
}

// NewFlagSet returns a FlagSet that stops at the first non-flag argument and
// reports errors to w instead of exiting.
func NewFlagSet(name string, w io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(w)
	fs.Usage = func() { Usage(w) }
	return fs
}
