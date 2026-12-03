// SPDX-License-Identifier: Apache-2.0

package plugins

import (
	"errors"
	"flag"
	"fmt"
	"github.com/StepanKomis/fgss/src/internal/cli/exit"
	"io"
	"log/slog"
	"strings"

	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
	"github.com/StepanKomis/fgss/src/internal/plugin"
)

// Run handles `fgss plugins [--desc] [query...]`: the names usable as
// <script> in `fgss run` - installed plugins plus runnable files in the
// current directory - narrowed to names containing the query. Shell
// completion uses it. With --desc each line is "name<TAB>plugin|local".
func Run(args []string, stdout, stderr io.Writer, log *slog.Logger) int {
	fs := cli_out.NewFlagSet("plugins", stderr)
	desc := fs.Bool("desc", false, "print a tab and the kind (plugin or local) after each name")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exit.OK
		}
		log.Error("invalid plugins arguments", "err", err)
		return exit.Usage
	}
	query := strings.ToLower(strings.Join(fs.Args(), " "))

	seen := map[string]bool{}
	emit := func(names []string, kind string) {
		for _, n := range names {
			if seen[n] || !strings.Contains(strings.ToLower(n), query) {
				continue
			}
			seen[n] = true
			if *desc {
				fmt.Fprintf(stdout, "%s\t%s\n", n, kind)
			} else {
				fmt.Fprintln(stdout, n)
			}
		}
	}
	// A file in the current directory wins over a plugin of the same name
	// (that is the order plugin.Resolve uses), so list it first.
	emit(plugin.Local("."), "local")
	emit(plugin.List(), "plugin")
	return exit.OK
}
