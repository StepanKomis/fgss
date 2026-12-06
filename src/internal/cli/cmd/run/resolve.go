// SPDX-License-Identifier: Apache-2.0

package run

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"text/tabwriter"

	"github.com/StepanKomis/fgss/src/internal/config"
	"github.com/StepanKomis/fgss/src/internal/inventory"
)

// resolveTargets turns the host arguments of `run` into host names to run on
// and, for hosts defined in hosts.inv, how ssh reaches them.
//
//   - @group expands to its members (announced on stderr); @all is every host.
//   - Otherwise, with host_matching, a part of a name that matches exactly one
//     inventory host is expanded (announced too, so a typo never silently
//     picks a host); an ambiguous part is an error listing the candidates.
//
// Duplicates are dropped. The inventory is read once. All problems are
// reported before it returns false, so one run shows every bad host, and
// nothing runs when any is bad.
func resolveTargets(args []string, cfg config.Config, stderr io.Writer, log *slog.Logger) ([]string, map[string]inventory.Conn, bool) {
	inv, err := inventory.LoadInventory()
	var ie *inventory.InvError
	if errors.As(err, &ie) {
		log.Error("reading inventory", "err", err)
		fmt.Fprintln(stderr, "fgss: cannot read inventory:", err)
		return nil, nil, false
	} else if err != nil {
		// Not fatal: ssh itself may still read the config.
		log.Warn("reading ssh config", "err", err)
	}
	var out []string
	seen := map[string]bool{}
	add := func(t string) {
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	good := true
	for _, a := range args {
		if strings.HasPrefix(a, "@") {
			members, err := inv.Expand(a)
			if err != nil {
				log.Error("group", "arg", a, "err", err)
				fmt.Fprintln(stderr, "fgss:", err)
				good = false
				continue
			}
			log.Info("group expanded", "group", a, "hosts", members)
			fmt.Fprintf(stderr, "fgss: %s -> %s\n", a, strings.Join(members, ", "))
			for _, m := range members {
				add(m)
			}
			continue
		}
		t, ok := resolveTarget(a, inv.Hosts, cfg, stderr, log)
		if !ok {
			good = false
			continue
		}
		add(t)
	}
	conns := map[string]inventory.Conn{}
	for _, t := range out {
		c, err := inv.Conn(t, cfg.Keys)
		if err != nil {
			log.Error("connection", "host", t, "err", err)
			fmt.Fprintln(stderr, "fgss:", err)
			good = false
			continue
		}
		if c.Dest != t || len(c.Opts) > 0 {
			conns[t] = c
		}
	}
	return out, conns, good
}

// resolveTarget resolves one host argument against hosts (loaded from the
// inventory when nil).
func resolveTarget(arg string, hosts []inventory.Host, cfg config.Config, stderr io.Writer, log *slog.Logger) (string, bool) {
	if !cfg.HostMatching {
		return arg, true
	}
	all := hosts
	if all == nil {
		var err error
		if all, err = inventory.Load(); err != nil {
			// Not fatal: ssh itself may still read the config.
			log.Warn("reading ssh config", "err", err)
			return arg, true
		}
	}
	target, matches, ok := inventory.Resolve(all, arg)
	if !ok {
		log.Error("ambiguous host", "arg", arg, "matches", len(matches))
		fmt.Fprintf(stderr, "fgss: %q matches several hosts:\n", arg)
		tw := tabwriter.NewWriter(stderr, 0, 4, 2, ' ', 0)
		for _, h := range matches {
			fmt.Fprintf(tw, "  %s\t%s\n", h.Alias, h.Target())
		}
		tw.Flush()
		return arg, false
	}
	if target != arg {
		log.Info("host resolved", "arg", arg, "alias", target)
		fmt.Fprintf(stderr, "fgss: using host %s\n", target)
	}
	return target, true
}
