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
// (hosts.inv; ~/.ssh/config only when there is no hosts.inv, or with --ssh),
// optionally narrowed to hosts matching every query term.
// --names prints only aliases, one per line, for shell completion; with
// --desc each line is "alias<TAB>user@host" so shells can show a menu.
func Run(args []string, stdout, stderr io.Writer, log *slog.Logger) int {
	fs := cli_out.NewFlagSet("hosts", stderr)
	names := fs.Bool("names", false, "print only aliases, one per line")
	desc := fs.Bool("desc", false, "like --names, with a tab and user@host after each alias")
	sshOnly := fs.Bool("ssh", false, "list the hosts of the ssh config (the source for generate/add) instead")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exit.OK
		}
		log.Error("invalid hosts arguments", "err", err)
		return exit.Usage
	}
	query := strings.Join(fs.Args(), " ")

	var all []inventory.Host
	var err error
	src := inventory.InvPath()
	if *sshOnly {
		src = inventory.ConfigPath()
		all, err = inventory.Load()
	} else {
		var inv inventory.Inventory
		inv, err = inventory.LoadInventory()
		all = inv.Hosts
	}
	if err != nil {
		log.Error("reading hosts", "err", err)
		fmt.Fprintln(stderr, "fgss: cannot read hosts:", err)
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
		fmt.Fprintf(stderr, "fgss: no hosts match %q in %s\n", query, src)
		return exit.Error
	}
	// One line per ssh "Host" entry: aliases joined with "/", user, host.
	tw := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
	shown := map[string]bool{}
	for _, h := range found {
		l := h.Label()
		if shown[l] {
			continue
		}
		shown[l] = true
		user := h.User
		if user == "" {
			user = "-"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", l, user, h.Dest(), strings.Join(h.Groups, ","))
	}
	tw.Flush()
	return exit.OK
}
