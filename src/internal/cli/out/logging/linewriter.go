// SPDX-License-Identifier: Apache-2.0

package logging

import (
	"bytes"
	"context"
	"log/slog"
	"regexp"
	"sync"
)

// LineWriter is an io.Writer that logs every complete line written to it as
// one record. It is meant to be teed next to a real output stream
// (io.MultiWriter), so what the user sees is also in the log.
type LineWriter struct {
	// Msg is the record message. The default marks output that is already
	// on the terminal; set another one for output that is not, so verbose
	// mode can show it.
	Msg   string
	mu    sync.Mutex
	log   *slog.Logger
	level slog.Level
	attrs []any
	buf   []byte
}

// NewLineWriter logs each line at level with message "output" plus attrs,
// for example NewLineWriter(l, slog.LevelInfo, "stream", "stdout").
func NewLineWriter(l *slog.Logger, level slog.Level, attrs ...any) *LineWriter {
	return &LineWriter{Msg: outputMsg, log: l, level: level, attrs: attrs}
}

func (w *LineWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexByte(w.buf, '\n')
		if i < 0 {
			break
		}
		w.emit(w.buf[:i])
		w.buf = w.buf[i+1:]
	}
	return len(p), nil
}

// Flush logs a trailing line that had no newline. Call it when the stream
// is finished.
func (w *LineWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.buf) > 0 {
		w.emit(w.buf)
		w.buf = nil
	}
}

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func (w *LineWriter) emit(line []byte) {
	line = ansi.ReplaceAll(line, nil)
	w.log.Log(context.Background(), w.level, w.Msg, append([]any{"line", string(bytes.TrimSuffix(line, []byte("\r")))}, w.attrs...)...)
}
