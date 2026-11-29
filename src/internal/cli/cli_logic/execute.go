// SPDX-License-Identifier: Apache-2.0

package cli_logic

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"

	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
	"github.com/StepanKomis/fgss/src/internal/cli/out/logging"
	"github.com/StepanKomis/fgss/src/internal/config"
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
	stdout = io.MultiWriter(stdout, outLog)
	stderr = io.MultiWriter(stderr, errLog)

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
			return exitOK
		}
		log.Error("invalid options", "err", err)
		return exitUsage
	}
	if *showVersion {
		fmt.Fprintln(stdout, "fgss", version.Version)
		return exitOK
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
		return exitUsage
	}

	switch rest[0] {
	case "version":
		fmt.Fprintln(stdout, "fgss", version.Version)
	case "help":
		cli_out.Usage(stdout)
	case "run":
		return runCmd(rest[1:], cfg, stdout, stderr, log)
	case "hosts":
		return hostsCmd(rest[1:], stdout, stderr, log)
	case "plugins":
		return pluginsCmd(rest[1:], stdout, stderr, log)
	case "config":
		return configCmd(rest[1:], loaded, stdout, stderr, log)
	case "completion":
		return completionCmd(rest[1:], stdout, stderr, log)
	default:
		log.Error("unknown command", "command", rest[0])
		fmt.Fprintf(stderr, "fgss: unknown command %q\n\n", rest[0])
		cli_out.Usage(stderr)
		return exitUsage
	}
	return exitOK
}

// runCmd handles `fgss run ...`: parse, resolve the script, run it remotely.
func runCmd(args []string, cfg config.Config, stdout, stderr io.Writer, log *slog.Logger) int {
	job, err := Parse(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		log.Error("invalid run arguments", "err", err)
		fmt.Fprintln(stderr, "fgss:", err)
		cli_out.Usage(stderr)
		return exitUsage
	}
	if !resolveHost(&job, cfg, stderr, log) {
		return exitUsage
	}
	resolved := plugin.Resolve(job.File)
	log.Info("resolved script", "arg", job.File, "path", resolved)
	job.File = resolved
	if err := remote.New(stdout, stderr, log).WithConfig(cfg).Run(job); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return exitError
	}
	return exitOK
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
