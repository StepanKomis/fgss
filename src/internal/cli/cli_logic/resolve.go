// SPDX-License-Identifier: Apache-2.0

package cli_logic

import (
	"fmt"
	"io"
	"log/slog"
	"text/tabwriter"

	"github.com/StepanKomis/fgss/src/internal/config"
	"github.com/StepanKomis/fgss/src/internal/inventory"
	"github.com/StepanKomis/fgss/src/internal/remote"
)

// resolveHost lets `run` accept a part of a host name. An exact alias or
// user@host is used as-is; a part that matches exactly one inventory host is
// expanded (and announced on stderr, so a typo never silently picks a host);
// an ambiguous part is an error listing the candidates. It returns false when
// run must not continue.
func resolveHost(job *remote.Job, cfg config.Config, stderr io.Writer, log *slog.Logger) bool {
	if !cfg.HostMatching {
		return true
	}
	all, err := inventory.Load()
	if err != nil {
		// Not fatal: ssh itself may still read the config.
		log.Warn("reading ssh config", "err", err)
		return true
	}
	target, matches, ok := inventory.Resolve(all, job.Target)
	if !ok {
		log.Error("ambiguous host", "arg", job.Target, "matches", len(matches))
		fmt.Fprintf(stderr, "fgss: %q matches several hosts:\n", job.Target)
		tw := tabwriter.NewWriter(stderr, 0, 4, 2, ' ', 0)
		for _, h := range matches {
			fmt.Fprintf(tw, "  %s\t%s\n", h.Alias, h.Target())
		}
		tw.Flush()
		return false
	}
	if target != job.Target {
		log.Info("host resolved", "arg", job.Target, "alias", target)
		fmt.Fprintf(stderr, "fgss: using host %s\n", target)
		job.Target = target
	}
	return true
}
