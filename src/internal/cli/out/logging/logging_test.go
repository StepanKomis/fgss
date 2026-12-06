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

func TestDir(t *testing.T) {
	t.Setenv("FGSS_LOG_DIR", "")
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	old := SystemDir
	defer func() { SystemDir = old }()

	// Usable system dir: logs go to <system>/<username>, private to the user.
	SystemDir = filepath.Join(t.TempDir(), "log", "fgss")
	d, err := Dir()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(d) != SystemDir {
		t.Errorf("Dir() = %q, want a subdirectory of %q", d, SystemDir)
	}
	if fi, err := os.Stat(d); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("user dir = %v, %v; want mode 0700", fi, err)
	}

	// Unusable system dir (a file is in the way): fall back to XDG state.
	blocker := filepath.Join(t.TempDir(), "file")
	os.WriteFile(blocker, nil, 0o600)
	SystemDir = blocker
	d, _ = Dir()
	if want := filepath.Join(os.Getenv("XDG_STATE_HOME"), "fgss"); d != want {
		t.Errorf("fallback Dir() = %q, want %q", d, want)
	}

	// Explicit override wins.
	t.Setenv("FGSS_LOG_DIR", "/x")
	if d, _ := Dir(); d != "/x" {
		t.Errorf("override Dir() = %q", d)
	}
}

func TestForHost(t *testing.T) {
	base, dir := t.TempDir(), t.TempDir()
	l, err := New(base, slog.LevelInfo)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	h, closeHost, err := forHostIn(l.Logger, dir, "web/1")
	if err != nil {
		t.Fatal(err)
	}
	h.Debug("hidden")
	h.Info("hello")
	h.Error("boom")
	closeHost()

	hd := filepath.Join(dir, "web_1")
	all, errs := read(t, filepath.Join(hd, AllFile)), read(t, filepath.Join(hd, ErrorFile))
	if strings.Contains(all, "hidden") || !strings.Contains(all, "hello") || !strings.Contains(all, "host=web/1") {
		t.Errorf("host all.log = %q", all)
	}
	if strings.Contains(errs, "hello") || !strings.Contains(errs, "boom") {
		t.Errorf("host error.log = %q", errs)
	}
	if !strings.Contains(read(t, filepath.Join(base, AllFile)), "hello") {
		t.Error("base log lost the record")
	}
}
