// SPDX-License-Identifier: Apache-2.0

package logging

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestErrorsGoToBothFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	l, err := New(dir, slog.LevelInfo)
	if err != nil {
		t.Fatal(err)
	}
	l.Debug("dbg-msg")
	l.Info("info-msg")
	l.Error("err-msg", "cause", "scp: boom")
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}

	all := read(t, filepath.Join(dir, AllFile))
	errs := read(t, filepath.Join(dir, ErrorFile))

	if strings.Contains(all, "dbg-msg") {
		t.Errorf("all.log must respect the level: %q", all)
	}
	if !strings.Contains(all, "info-msg") || !strings.Contains(all, "err-msg") {
		t.Errorf("all.log = %q", all)
	}
	if strings.Contains(errs, "info-msg") || !strings.Contains(errs, "err-msg") || !strings.Contains(errs, "scp: boom") {
		t.Errorf("error.log = %q", errs)
	}
}

func TestAppends(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 2; i++ {
		l, err := New(dir, slog.LevelInfo)
		if err != nil {
			t.Fatal(err)
		}
		l.Info("run")
		l.Close()
	}
	if n := strings.Count(read(t, filepath.Join(dir, AllFile)), "run"); n != 2 {
		t.Errorf("want 2 entries, got %d", n)
	}
}
