// SPDX-License-Identifier: Apache-2.0

// Package groups implements `fgss groups`.
package groups

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/StepanKomis/fgss/src/internal/cli/exit"
	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
	"github.com/StepanKomis/fgss/src/internal/inventory"
)

// Run handles `fgss groups [--names] [group...]`: list the groups of
// hosts.inv with their members. With group names (with or without @) only
// those are shown. --names prints only "@group" per line, for completion.
func Run(args []string, stdout, stderr io.Writer, log *slog.Logger) int {
	fs := cli_out.NewFlagSet("groups", stderr)
	names := fs.Bool("names", false, "print only @group names, one per line")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exit.OK
		}
		log.Error("invalid groups arguments", "err", err)
		return exit.Usage
	}

	inv, err := inventory.LoadInventory()
	var ie *inventory.InvError
	if errors.As(err, &ie) {
		log.Error("reading inventory", "err", err)
		fmt.Fprintln(stderr, "fgss: cannot read inventory:", err)
		return exit.Error
	}

	want := fs.Args()
	var all []string
	for g := range inv.Groups {
		all = append(all, g)
	}
	sort.Strings(all)
	if len(want) > 0 {
		all = all[:0]
		for _, w := range want {
			g := strings.TrimPrefix(w, "@")
			if _, ok := inv.Groups[g]; !ok {
				fmt.Fprintf(stderr, "fgss: unknown group @%s\n", g)
				return exit.Error
			}
			all = append(all, g)
		}
	}
	log.Info("groups", "shown", len(all))

	if *names {
		for _, g := range all {
			fmt.Fprintln(stdout, "@"+g)
		}
		return exit.OK
	}
	if len(all) == 0 {
		p := inventory.InvPath()
		if _, err := os.Stat(p); err != nil {
			fmt.Fprintf(stderr, "fgss: no inventory file %s (create it with [group NAME] and [host NAME] sections, see hosts.inv.example)\n", p)
		} else {
			fmt.Fprintf(stderr, "fgss: no groups in %s\n", p)
		}
		return exit.Error
	}
	tw := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
	for _, g := range all {
		members, _ := inv.Expand("@" + g)
		fmt.Fprintf(tw, "@%s\t%d\t%s\n", g, len(members), strings.Join(members, ", "))
	}
	tw.Flush()
	return exit.OK
}
