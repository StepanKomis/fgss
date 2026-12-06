// SPDX-License-Identifier: Apache-2.0

// Package add implements `fgss add`.
package add

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/StepanKomis/fgss/src/internal/cli/cmd/generate"
	"github.com/StepanKomis/fgss/src/internal/cli/exit"
	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
)

// Run handles `fgss add [-i <ssh-config>] [--group g1,g2] <host>...`.
func Run(args []string, stdout, stderr io.Writer, log *slog.Logger) int {
	fs := cli_out.NewFlagSet("add", stderr)
	in := fs.String("i", "", "ssh config to read (default ~/.ssh/config)")
	group := fs.String("group", "", "comma-separated groups to put the host(s) in")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exit.OK
		}
		log.Error("invalid add arguments", "err", err)
		return exit.Usage
	}
	if fs.NArg() == 0 {
		fmt.Fprintln(stderr, "fgss: add needs at least one host from the ssh config")
		return exit.Usage
	}
	var groups []string
	for _, g := range strings.Split(*group, ",") {
		if g = strings.TrimSpace(strings.TrimPrefix(g, "@")); g != "" {
			groups = append(groups, g)
		}
	}
	return generate.Do(*in, fs.Args(), groups, stdout, stderr, log)
}
