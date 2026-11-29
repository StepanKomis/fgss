// SPDX-License-Identifier: Apache-2.0

// Package logging writes fgss's diagnostic logs. Everything goes to all.log;
// errors (and worse) are also written to error.log. Nothing is printed to the
// terminal, so user-facing messages stay short while the details are kept here.
package logging

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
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
// all.log; error.log always receives slog.LevelError and above.
func New(dir string, level slog.Leveler) (*Logger, error) {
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
	h := slog.NewMultiHandler(
		slog.NewTextHandler(all, &slog.HandlerOptions{Level: level}),
		slog.NewTextHandler(errf, &slog.HandlerOptions{Level: slog.LevelError}),
	)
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
