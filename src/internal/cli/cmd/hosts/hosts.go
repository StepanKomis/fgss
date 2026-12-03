// SPDX-License-Identifier: Apache-2.0

package hosts

import (
	"errors"
	"flag"
	"fmt"
	"github.com/StepanKomis/fgss/src/internal/cli/exit"
	"io"
	"log/slog"
	"strings"
	"text/tabwriter"

	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
	"github.com/StepanKomis/fgss/src/internal/inventory"
)

// Run handles `fgss hosts [--names] [query...]`: list the inventory
// (~/.ssh/config), optionally narrowed to hosts matching every query term.
// --names prints only aliases, one per line, for shell completion; with
// --desc each line is "alias<TAB>user@host" so shells can show a menu.
func Run(args []string, stdout, stderr io.Writer, log *slog.Logger) int {
	fs := cli_out.NewFlagSet("hosts", stderr)
	names := fs.Bool("names", false, "print only aliases, one per line")
	desc := fs.Bool("desc", false, "like --names, with a tab and user@host after each alias")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exit.OK
		}
		log.Error("invalid hosts arguments", "err", err)
		return exit.Usage
	}
	query := strings.Join(fs.Args(), " ")

	all, err := inventory.Load()
	if err != nil {
		log.Error("reading ssh config", "path", inventory.ConfigPath(), "err", err)
		fmt.Fprintln(stderr, "fgss: cannot read ssh config:", err)
		return exit.Error
	}
	found := inventory.Search(all, query)
	log.Info("hosts", "query", query, "found", len(found))

	if *names || *desc {
		for _, h := range found {
			if *desc {
				fmt.Fprintf(stdout, "%s\t%s\n", h.Alias, h.Target())
			} else {
				fmt.Fprintln(stdout, h.Alias)
			}
		}
		return exit.OK
	}
	if len(found) == 0 {
		fmt.Fprintf(stderr, "fgss: no hosts match %q in %s\n", query, inventory.ConfigPath())
		return exit.Error
	}
	tw := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
	for _, h := range found {
		fmt.Fprintf(tw, "%s\t%s\n", h.Alias, h.Target())
	}
	tw.Flush()
	return exit.OK
}
