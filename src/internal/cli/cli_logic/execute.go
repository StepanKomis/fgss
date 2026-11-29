// SPDX-License-Identifier: Apache-2.0

package cli_logic

import (
	"errors"
	"flag"
	"fmt"
	"io"

	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
	"github.com/StepanKomis/fgss/src/internal/plugin"
	"github.com/StepanKomis/fgss/src/internal/remote"
	"github.com/StepanKomis/fgss/src/internal/version"
)

const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

// Execute runs fgss with the arguments after the program name and returns
// the process exit code.
func Execute(args []string, stdout, stderr io.Writer) int {
	fs := cli_out.NewFlagSet("fgss", stderr)
	showVersion := fs.Bool("version", false, "print the version")
	verbose := fs.Bool("verbose", false, "enable verbose output")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if *showVersion {
		fmt.Fprintln(stdout, "fgss", version.Version)
		return exitOK
	}
	if *verbose {
		// TODO: implement verbose logic
	}

	rest := fs.Args()
	if len(rest) == 0 {
		cli_out.Usage(stderr)
		return exitUsage
	}

	switch rest[0] {
	case "version":
		fmt.Fprintln(stdout, "fgss", version.Version)
	case "help":
		cli_out.Usage(stdout)
	case "run":
		return runCmd(rest[1:], stderr)
	default:
		fmt.Fprintf(stderr, "fgss: unknown command %q\n\n", rest[0])
		cli_out.Usage(stderr)
		return exitUsage
	}
	return exitOK
}

// runCmd handles `fgss run ...`: parse, resolve the script, run it remotely.
func runCmd(args []string, stderr io.Writer) int {
	job, err := Parse(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		fmt.Fprintln(stderr, "fgss:", err)
		cli_out.Usage(stderr)
		return exitUsage
	}
	job.File = plugin.Resolve(job.File)
	if err := remote.New().Run(job); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return exitError
	}
	return exitOK
}