// SPDX-License-Identifier: Apache-2.0

// Package logging writes fgss's diagnostic logs. Everything goes to all.log;
// errors (and worse) are also written to error.log. Nothing is printed to the
// terminal, so user-facing messages stay short while the details are kept here.
package logging

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/user"
	"path/filepath"
	"strings"
)

const (
	AllFile   = "all.log"
	ErrorFile = "error.log"
)

// Logger is a slog.Logger that owns the log files behind it.
type Logger struct {
	*slog.Logger
	files []*os.File
}

// New opens (creating if needed) all.log and error.log in dir, in append
// mode, and returns a Logger writing to both. level is the minimum level for
// all.log; error.log always receives slog.LevelError and above. Records are
// also sent to any extra handlers.
func New(dir string, level slog.Leveler, extra ...slog.Handler) (*Logger, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create log dir: %w", err)
	}
	all, err := openLog(filepath.Join(dir, AllFile))
	if err != nil {
		return nil, err
	}
	errf, err := openLog(filepath.Join(dir, ErrorFile))
	if err != nil {
		all.Close()
		return nil, err
	}
	handlers := append([]slog.Handler{
		slog.NewTextHandler(all, &slog.HandlerOptions{Level: level}),
		slog.NewTextHandler(errf, &slog.HandlerOptions{Level: slog.LevelError}),
	}, extra...)
	h := slog.NewMultiHandler(handlers...)
	return &Logger{Logger: slog.New(h), files: []*os.File{all, errf}}, nil
}

func openLog(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open log: %w", err)
	}
	return f, nil
}

// Close closes both log files.
func (l *Logger) Close() error {
	var errs []error
	for _, f := range l.files {
		errs = append(errs, f.Close())
	}
	return errors.Join(errs...)
}

// SystemDir is the world-writable (sticky, like /tmp) directory the packages
// install. Each user logs into their own subdirectory of it.
var SystemDir = "/var/log/fgss"

// Dir returns the directory this user's logs are written to:
//
//  1. $FGSS_LOG_DIR, if set;
//  2. SystemDir/<username>, created 0700 so users cannot read each other's logs;
//  3. if that is not possible (fgss not installed from a package, or no
//     permission), $XDG_STATE_HOME/fgss or ~/.local/state/fgss.
func Dir() (string, error) {
	if d := os.Getenv("FGSS_LOG_DIR"); d != "" {
		return d, nil
	}
	if u, err := user.Current(); err == nil {
		d := filepath.Join(SystemDir, strings.ReplaceAll(u.Username, string(filepath.Separator), "_"))
		if os.MkdirAll(d, 0o700) == nil {
			return d, nil
		}
	}
	if d := os.Getenv("XDG_STATE_HOME"); d != "" {
		return filepath.Join(d, "fgss"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state", "fgss"), nil
}

// Discard returns a logger that drops everything. It is used when the log
// files cannot be opened, so logging never stops fgss from working.
func Discard() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

// ForHost returns a logger that writes to base and also to all.log and
// error.log in a per-host subdirectory of the log directory (Dir), plus a
// function that closes those files. The host files follow base's level. If
// they cannot be opened the error is returned together with base itself, so
// the run can go on without them.
func ForHost(base *slog.Logger, host string) (*slog.Logger, func(), error) {
	dir, err := Dir()
	if err != nil {
		return base, func() {}, fmt.Errorf("host log dir: %w", err)
	}
	return forHostIn(base, dir, host)
}

func forHostIn(base *slog.Logger, dir, host string) (*slog.Logger, func(), error) {
	dir = filepath.Join(dir, hostDirName(host))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return base, func() {}, fmt.Errorf("create host log dir: %w", err)
	}
	all, err := openLog(filepath.Join(dir, AllFile))
	if err != nil {
		return base, func() {}, err
	}
	errf, err := openLog(filepath.Join(dir, ErrorFile))
	if err != nil {
		all.Close()
		return base, func() {}, err
	}
	h := slog.NewMultiHandler(
		base.Handler(),
		followLevel{slog.NewTextHandler(all, &slog.HandlerOptions{Level: slog.LevelDebug}), base},
		slog.NewTextHandler(errf, &slog.HandlerOptions{Level: slog.LevelError}),
	)
	return slog.New(h).With("host", host), func() { all.Close(); errf.Close() }, nil
}

// hostDirName makes a host name safe to use as one path element.
func hostDirName(host string) string {
	n := strings.NewReplacer("/", "_", string(filepath.Separator), "_").Replace(host)
	if n == "" || n == "." || n == ".." {
		return "_" + n
	}
	return n
}

// followLevel enables a record only if base would log it too.
type followLevel struct {
	slog.Handler
	base *slog.Logger
}

func (f followLevel) Enabled(ctx context.Context, l slog.Level) bool {
	return f.base.Enabled(ctx, l) && f.Handler.Enabled(ctx, l)
}
func (f followLevel) WithAttrs(a []slog.Attr) slog.Handler {
	return followLevel{f.Handler.WithAttrs(a), f.base}
}
func (f followLevel) WithGroup(n string) slog.Handler {
	return followLevel{f.Handler.WithGroup(n), f.base}
}
