// SPDX-License-Identifier: Apache-2.0

// Package run implements `fgss run`.
package run

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"

	"github.com/StepanKomis/fgss/src/internal/cli/exit"
	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
	"github.com/StepanKomis/fgss/src/internal/config"
	"github.com/StepanKomis/fgss/src/internal/plugin"
)

// Run handles `fgss run ...`: parse, resolve hosts and script, run it on
// every host.
func Run(args []string, cfg config.Config, stdout, stderr io.Writer, log *slog.Logger) int {
	spec, err := Parse(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exit.OK
		}
		log.Error("invalid run arguments", "err", err)
		fmt.Fprintln(stderr, "fgss:", err)
		cli_out.Usage(stderr)
		return exit.Usage
	}
	targets, conns, ok := resolveTargets(spec.Targets, cfg, stderr, log)
	if !ok {
		return exit.Usage
	}
	spec.Conns = conns
	resolved := plugin.Resolve(spec.File)
	log.Info("resolved script", "arg", spec.File, "path", resolved, "hosts", targets)
	spec.File = resolved
	return runHosts(spec, targets, cfg, stdout, stderr, log)
}
