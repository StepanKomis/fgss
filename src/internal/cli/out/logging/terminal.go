// SPDX-License-Identifier: Apache-2.0

package logging

import (
	"context"
	"io"
	"log/slog"
)

// outputMsg is the message of the records LineWriter emits. The terminal
// already shows that output, so the terminal handler skips it.
const outputMsg = "output"

type terminal struct{ slog.Handler }

// NewTerminalHandler returns a handler that prints log records to w without
// timestamps, skipping the records that merely echo what is already on the
// terminal. w must not feed back into the logger.
func NewTerminalHandler(w io.Writer, level slog.Leveler) slog.Handler {
	return terminal{slog.NewTextHandler(w, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	})}
}

func (t terminal) Handle(ctx context.Context, r slog.Record) error {
	if r.Message == outputMsg {
		return nil
	}
	return t.Handler.Handle(ctx, r)
}

func (t terminal) WithAttrs(a []slog.Attr) slog.Handler { return terminal{t.Handler.WithAttrs(a)} }
func (t terminal) WithGroup(n string) slog.Handler      { return terminal{t.Handler.WithGroup(n)} }
