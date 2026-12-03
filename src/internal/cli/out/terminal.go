// SPDX-License-Identifier: Apache-2.0

package cli_out

import (
	"io"
	"os"
)

// Terminaler is implemented by writers that wrap a stream and know whether
// it is a terminal.
type Terminaler interface{ IsTerminal() bool }

// IsTerminal reports whether w ends up on a terminal (and NO_COLOR is unset).
func IsTerminal(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if t, ok := w.(Terminaler); ok {
		return t.IsTerminal()
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

// TeeWriter writes to w and remembers whether the original stream was a
// terminal, so wrapping it does not hide that.
type TeeWriter struct {
	io.Writer
	tty bool
}

// NewTee wraps w (a stream to be teed) keeping w's terminal status.
func NewTee(orig io.Writer, tee io.Writer) *TeeWriter {
	return &TeeWriter{Writer: io.MultiWriter(orig, tee), tty: IsTerminal(orig)}
}

func (t *TeeWriter) IsTerminal() bool { return t.tty }
