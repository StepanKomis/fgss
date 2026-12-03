// SPDX-License-Identifier: Apache-2.0

package cli_logic

import (
	"bytes"
	"log/slog"
	"strings"
	"sync"
	"testing"
)

func TestPrefixWriter(t *testing.T) {
	var buf bytes.Buffer
	var mu sync.Mutex
	w := newPrefixWriter(&buf, "[h] ", &mu)
	w.Write([]byte("one\ntw"))
	w.Write([]byte("o\nthree"))
	w.Flush()
	if got, want := buf.String(), "[h] one\n[h] two\n[h] three\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSummarize(t *testing.T) {
	var buf bytes.Buffer
	res := []result{{target: "a"}, {target: "b", err: errTest("boom")}, {target: "c", skipped: true}}
	if code := summarize(res, &buf, discardLog()); code != exitError {
		t.Errorf("code = %d", code)
	}
	for _, want := range []string{"3 hosts: 1 ok, 1 failed, 1 skipped", "b: boom", "c: skipped"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("summary %q lacks %q", buf.String(), want)
		}
	}
	buf.Reset()
	if code := summarize([]result{{target: "a"}, {target: "b"}}, &buf, discardLog()); code != exitOK {
		t.Errorf("all ok: code = %d", code)
	}
}

type errTest string

func (e errTest) Error() string { return string(e) }

func discardLog() *slog.Logger { return slog.New(slog.DiscardHandler) }
