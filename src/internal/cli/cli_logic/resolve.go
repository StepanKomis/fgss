// SPDX-License-Identifier: Apache-2.0

package cli_logic

import (
	"fmt"
	"io"
	"log/slog"
	"text/tabwriter"

	"github.com/StepanKomis/fgss/src/internal/config"
	"github.com/StepanKomis/fgss/src/internal/inventory"
)

// resolveTargets lets `run` accept a part of a host name. An exact alias or
// user@host is used as-is; a part that matches exactly one inventory host is
// expanded (and announced on stderr, so a typo never silently picks a host);
// an ambiguous part is an error listing the candidates. Duplicates are
// dropped. The
// inventory is read once. All problems are reported before it returns false,
// so one run shows every bad host, and nothing runs when any is bad.
func resolveTargets(args []string, cfg config.Config, stderr io.Writer, log *slog.Logger) ([]string, bool) {
	var all []inventory.Host
	if cfg.HostMatching {
		var err error
		if all, err = inventory.Load(); err != nil {
			log.Warn("reading ssh config", "err", err)
		}
	}
	var out []string
	seen := map[string]bool{}
	good := true
	for _, a := range args {
		t, ok := resolveTarget(a, all, cfg, stderr, log)
		if !ok {
			good = false
		} else if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out, good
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
