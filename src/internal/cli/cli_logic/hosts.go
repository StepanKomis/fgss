// SPDX-License-Identifier: Apache-2.0

package cli_logic

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"text/tabwriter"

	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
	"github.com/StepanKomis/fgss/src/internal/inventory"
)

// hostsCmd handles `fgss hosts [--names] [query...]`: list the inventory
// (~/.ssh/config), optionally narrowed to hosts matching every query term.
// --names prints only aliases, one per line, for shell completion.
func hostsCmd(args []string, stdout, stderr io.Writer, log *slog.Logger) int {
	fs := cli_out.NewFlagSet("hosts", stderr)
	names := fs.Bool("names", false, "print only aliases, one per line")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		log.Error("invalid hosts arguments", "err", err)
		return exitUsage
	}
	query := strings.Join(fs.Args(), " ")

	all, err := inventory.Load()
	if err != nil {
		log.Error("reading ssh config", "path", inventory.ConfigPath(), "err", err)
		fmt.Fprintln(stderr, "fgss: cannot read ssh config:", err)
		return exitError
	}
	found := inventory.Search(all, query)
	log.Info("hosts", "query", query, "found", len(found))

	if *names {
		for _, h := range found {
			fmt.Fprintln(stdout, h.Alias)
		}
		return exitOK
	}
	if len(found) == 0 {
		fmt.Fprintf(stderr, "fgss: no hosts match %q in %s\n", query, inventory.ConfigPath())
		return exitError
	}
	tw := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
	for _, h := range found {
		fmt.Fprintf(tw, "%s\t%s\n", h.Alias, h.Target())
	}
	tw.Flush()
	return exitOK
}
