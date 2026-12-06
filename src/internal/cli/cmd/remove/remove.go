// SPDX-License-Identifier: Apache-2.0

// Package remove implements `fgss remove`.
package remove

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"

	"github.com/StepanKomis/fgss/src/internal/cli/exit"
	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
	"github.com/StepanKomis/fgss/src/internal/inventory"
)

// Run handles `fgss remove <host>...`: delete the [host] sections from
// hosts.inv. The ssh config is never touched.
func Run(args []string, stdout, stderr io.Writer, log *slog.Logger) int {
	fs := cli_out.NewFlagSet("remove", stderr)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exit.OK
		}
		log.Error("invalid remove arguments", "err", err)
		return exit.Usage
	}
	if fs.NArg() == 0 {
		fmt.Fprintln(stderr, "fgss: remove needs at least one host")
		return exit.Usage
	}
	path := inventory.InvPath()
	code := exit.OK
	for _, a := range fs.Args() {
		ok, err := inventory.RemoveHost(path, a)
		log.Info("remove", "host", a, "found", ok, "err", err)
		switch {
		case err != nil:
			fmt.Fprintln(stderr, "fgss:", err)
			return exit.Error
		case !ok:
			fmt.Fprintf(stderr, "fgss: %s is not in %s\n", a, path)
			code = exit.Error
		default:
			fmt.Fprintf(stdout, "removed: %s\n", a)
		}
	}
	return code
}
