// SPDX-License-Identifier: Apache-2.0

package config

import (
	"errors"
	"flag"
	"fmt"
	"github.com/StepanKomis/fgss/src/internal/cli/exit"
	"io"
	"log/slog"

	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
	appconfig "github.com/StepanKomis/fgss/src/internal/config"
)

// Run handles `fgss config [--example]`: print the settings in effect
// and the files they came from, or the documented example config file.
func Run(args []string, loaded appconfig.Result, stdout, stderr io.Writer, log *slog.Logger) int {
	fs := cli_out.NewFlagSet("config", stderr)
	example := fs.Bool("example", false, "print the documented example config file")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exit.OK
		}
		log.Error("invalid config arguments", "err", err)
		return exit.Usage
	}
	if fs.NArg() > 0 {
		log.Error("unexpected config arguments", "args", fs.Args())
		fmt.Fprintln(stderr, "fgss: config takes no arguments")
		return exit.Usage
	}
	if *example {
		fmt.Fprint(stdout, appconfig.Example)
		return exit.OK
	}
	fmt.Fprintln(stdout, "# files read (later ones override earlier ones):")
	if len(loaded.Files) == 0 {
		fmt.Fprintln(stdout, "#   none, using the defaults")
	}
	for _, f := range loaded.Files {
		fmt.Fprintln(stdout, "#  ", f)
	}
	fmt.Fprintf(stdout, "# looked for: %s, %s\n", appconfig.SystemPath, appconfig.UserPath())
	fmt.Fprint(stdout, loaded.Config.Format())
	return exit.OK
}
