// SPDX-License-Identifier: Apache-2.0

package cli_logic

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"

	cmdadd "github.com/StepanKomis/fgss/src/internal/cli/cmd/add"
	cmdcompletion "github.com/StepanKomis/fgss/src/internal/cli/cmd/completion"
	cmdconfig "github.com/StepanKomis/fgss/src/internal/cli/cmd/config"
	cmdgenerate "github.com/StepanKomis/fgss/src/internal/cli/cmd/generate"
	cmdgroups "github.com/StepanKomis/fgss/src/internal/cli/cmd/groups"
	cmdhosts "github.com/StepanKomis/fgss/src/internal/cli/cmd/hosts"
	cmdplugins "github.com/StepanKomis/fgss/src/internal/cli/cmd/plugins"
	cmdremove "github.com/StepanKomis/fgss/src/internal/cli/cmd/remove"
	cmdrun "github.com/StepanKomis/fgss/src/internal/cli/cmd/run"
	"github.com/StepanKomis/fgss/src/internal/cli/exit"
	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
	"github.com/StepanKomis/fgss/src/internal/cli/out/logging"
	"github.com/StepanKomis/fgss/src/internal/config"
	"github.com/StepanKomis/fgss/src/internal/version"
)

// Execute runs fgss with the arguments after the program name and returns
// the process exit code.
func Execute(args []string, stdout, stderr io.Writer) (code int) {
	// Verbose raises the log level to debug and echoes log records on the
	// terminal. Until the flag is parsed both stay off.
	loaded := config.Load()
	cfg := loaded.Config
	fileLevel := new(slog.LevelVar)
	fileLevel.Set(cfg.LogLevel)
	termLevel := new(slog.LevelVar)
	termLevel.Set(slog.LevelError + 1000)
	if cfg.Verbose {
		fileLevel.Set(slog.LevelDebug)
		termLevel.Set(slog.LevelDebug)
	}
	log, closeLog := openLog(stderr, fileLevel, logging.NewTerminalHandler(stderr, termLevel))
	defer closeLog()

	// Everything the user sees is also logged.
	outLog := logging.NewLineWriter(log, slog.LevelInfo, "stream", "stdout")
	errLog := logging.NewLineWriter(log, slog.LevelInfo, "stream", "stderr")
	defer outLog.Flush()
	defer errLog.Flush()
	stdout = cli_out.NewTee(stdout, outLog)
	stderr = cli_out.NewTee(stderr, errLog)

	log.Info("start", "version", version.Version, "args", args)
	log.Debug("config", "files", loaded.Files, "settings", cfg)
	for _, w := range loaded.Warnings {
		log.Warn("config", "err", w)
		fmt.Fprintln(stderr, "fgss: warning: config:", w)
	}
	defer func() { log.Info("exit", "code", code) }()

	fs := cli_out.NewFlagSet("fgss", stderr)
	showVersion := fs.Bool("version", false, "print the version")
	verbose := fs.Bool("verbose", false, "enable verbose output")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exit.OK
		}
		log.Error("invalid options", "err", err)
		return exit.Usage
	}
	if *showVersion {
		fmt.Fprintln(stdout, "fgss", version.Version)
		return exit.OK
	}
	if *verbose {
		fileLevel.Set(slog.LevelDebug)
		termLevel.Set(slog.LevelDebug)
		log.Debug("verbose enabled")
	}

	rest := fs.Args()
	if len(rest) == 0 {
		log.Error("no command given")
		cli_out.Usage(stderr)
		return exit.Usage
	}

	switch rest[0] {
	case "version":
		fmt.Fprintln(stdout, "fgss", version.Version)
	case "help":
		cli_out.Usage(stdout)
	case "run":
		return cmdrun.Run(rest[1:], cfg, stdout, stderr, log)
	case "hosts":
		return cmdhosts.Run(rest[1:], stdout, stderr, log)
	case "groups":
		return cmdgroups.Run(rest[1:], stdout, stderr, log)
	case "generate":
		return cmdgenerate.Run(rest[1:], stdout, stderr, log)
	case "add":
		return cmdadd.Run(rest[1:], os.Stdin, stdout, stderr, log)
	case "remove":
		return cmdremove.Run(rest[1:], stdout, stderr, log)
	case "plugins":
		return cmdplugins.Run(rest[1:], stdout, stderr, log)
	case "config":
		return cmdconfig.Run(rest[1:], loaded, stdout, stderr, log)
	case "completion":
		return cmdcompletion.Run(rest[1:], stdout, stderr, log)
	default:
		log.Error("unknown command", "command", rest[0])
		fmt.Fprintf(stderr, "fgss: unknown command %q\n\n", rest[0])
		cli_out.Usage(stderr)
		return exit.Usage
	}
	return exit.OK
}

// openLog opens the log files. If that fails, fgss still works: it warns once
// on stderr and logs nowhere.
func openLog(stderr io.Writer, level slog.Leveler, extra ...slog.Handler) (*slog.Logger, func()) {
	dir, err := logging.Dir()
	if err == nil {
		var l *logging.Logger
		if l, err = logging.New(dir, level, extra...); err == nil {
			return l.Logger, func() { l.Close() }
		}
	}
	fmt.Fprintln(stderr, "fgss: warning: logging disabled:", err)
	return logging.Discard(), func() {}
}
