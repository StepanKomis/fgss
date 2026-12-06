// SPDX-License-Identifier: Apache-2.0

// Package config reads fgss's configuration files.
//
// Only behaviour is configurable. Paths (plugin directory, log directory, ssh
// config) are fixed and deliberately have no setting. Files are read in this
// order, later ones overriding earlier ones:
//
//  1. built-in defaults (Default)
//  2. SystemPath, /etc/fgss/fgss.conf
//  3. the user file, $XDG_CONFIG_HOME/fgss/fgss.conf (~/.config/fgss/fgss.conf)
//
// Command-line flags override all of them. A missing file is not an error and
// a bad line only produces a warning, so a typo never stops fgss from working.
// Example is the documented example file that packages install.
package config

import (
	"bufio"
	_ "embed"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Example is the documented example configuration (every option, commented
// out at its default). It is installed as SystemPath and printed by
// `fgss config --example`.
//
//go:embed fgss.conf
var Example string

// SystemPath is the system-wide config file.
const SystemPath = "/etc/fgss/fgss.conf"

// systemPath is a variable so tests do not read the real file.
var systemPath = SystemPath

// Config holds the effective settings.
type Config struct {
	Verbose        bool              // debug log + echo it on the terminal (like --verbose)
	LogLevel       slog.Level        // minimum level written to all.log
	SSHOptions     []string          // extra arguments for ssh
	SCPOptions     []string          // extra arguments for scp
	RemoteTmpDir   string            // absolute remote directory the file is uploaded to
	KeepRemoteFile bool              // do not remove the uploaded file afterwards
	HostMatching   bool              // `run` may expand a part of a host name
	Keys           map[string]string // key.<name> = path: named ssh keys for hosts.inv
}

// Default returns the built-in settings.
func Default() Config {
	return Config{
		LogLevel:     slog.LevelInfo,
		RemoteTmpDir: "/tmp",
		HostMatching: true,
	}
}

// UserPath returns the per-user config file, or "" if the user's config
// directory cannot be determined.
func UserPath() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "fgss", "fgss.conf")
}

// Result is what Load found.
type Result struct {
	Config   Config
	Files    []string // files that were read, in order
	Warnings []error  // problems in them (bad lines); the rest still applied
}

// Load reads the system file and then the user file on top of the defaults.
func Load() Result {
	res := Result{Config: Default()}
	paths := []string{systemPath}
	if u := UserPath(); u != "" {
		paths = append(paths, u)
	}
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			if !os.IsNotExist(err) {
				res.Warnings = append(res.Warnings, fmt.Errorf("%s: %w", p, err))
			}
			continue
		}
		res.Files = append(res.Files, p)
		cfg, warns := Parse(f, res.Config)
		f.Close()
		res.Config = cfg
		for _, w := range warns {
			res.Warnings = append(res.Warnings, fmt.Errorf("%s:%w", p, w))
		}
	}
	return res
}

// Parse applies the settings read from r on top of base. Every problem is
// returned as a warning that starts with the line number; the valid lines are
// applied regardless.
func Parse(r io.Reader, base Config) (Config, []error) {
	cfg := base
	var warns []error
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(stripComment(sc.Text()))
		if line == "" {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		key, val = strings.ToLower(strings.TrimSpace(key)), unquote(strings.TrimSpace(val))
		if !ok || key == "" {
			warns = append(warns, fmt.Errorf("%d: expected key = value", n))
			continue
		}
		if err := cfg.set(key, val); err != nil {
			warns = append(warns, fmt.Errorf("%d: %s: %w", n, key, err))
		}
	}
	if err := sc.Err(); err != nil {
		warns = append(warns, err)
	}
	return cfg, warns
}

func (c *Config) set(key, val string) (err error) {
	switch key {
	case "verbose":
		c.Verbose, err = parseBool(val)
	case "log_level":
		c.LogLevel, err = parseLevel(val)
	case "ssh_options":
		c.SSHOptions = fields(val)
	case "scp_options":
		c.SCPOptions = fields(val)
	case "remote_tmp_dir":
		c.RemoteTmpDir, err = parseDir(val, c.RemoteTmpDir)
	case "keep_remote_file":
		c.KeepRemoteFile, err = parseBool(val)
	case "host_matching":
		c.HostMatching, err = parseBool(val)
	default:
		if name, ok := strings.CutPrefix(key, "key."); ok && name != "" {
			// copy so a base Config is never modified through the map
			m := make(map[string]string, len(c.Keys)+1)
			for k, v := range c.Keys {
				m[k] = v
			}
			m[name] = val
			c.Keys = m
			return nil
		}
		err = fmt.Errorf("unknown option")
	}
	return err
}

// stripComment removes a '#' comment: a '#' at the start of the line or after
// whitespace, outside quotes. A '#' inside a word (-o Foo=a#b) is kept.
func stripComment(s string) string {
	var quote rune
	for i, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '"' || r == '\'':
			quote = r
		case r == '#' && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t'):
			return s[:i]
		}
	}
	return s
}

// unquote drops one pair of surrounding quotes.
func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}

func parseBool(s string) (bool, error) {
	switch strings.ToLower(s) {
	case "true", "yes", "on", "1":
		return true, nil
	case "false", "no", "off", "0":
		return false, nil
	}
	return false, fmt.Errorf("invalid value %q (use true or false)", s)
}

func parseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	}
	return 0, fmt.Errorf("invalid value %q (use debug, info, warn or error)", s)
}

// parseDir accepts an absolute path of plain characters only, so it is safe to
// build into the remote command line. On error it keeps old.
func parseDir(s, old string) (string, error) {
	if s != "/" {
		s = strings.TrimRight(s, "/")
	}
	if !strings.HasPrefix(s, "/") || strings.Contains(s, "..") {
		return old, fmt.Errorf("invalid value %q (use an absolute path without \"..\")", s)
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("/._-", r)) {
			return old, fmt.Errorf("invalid value %q (only letters, digits and / . _ - are allowed)", s)
		}
	}
	return s, nil
}

// Format returns the settings as `key = value` lines, in the same form the
// config file uses.
func (c Config) Format() string {
	var b strings.Builder
	w := func(k, v string) { fmt.Fprintf(&b, "%s = %s\n", k, v) }
	w("verbose", strconv.FormatBool(c.Verbose))
	w("log_level", strings.ToLower(c.LogLevel.String()))
	w("ssh_options", strings.Join(c.SSHOptions, " "))
	w("scp_options", strings.Join(c.SCPOptions, " "))
	w("remote_tmp_dir", c.RemoteTmpDir)
	w("keep_remote_file", strconv.FormatBool(c.KeepRemoteFile))
	w("host_matching", strconv.FormatBool(c.HostMatching))
	names := make([]string, 0, len(c.Keys))
	for k := range c.Keys {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		w("key."+k, c.Keys[k])
	}
	return b.String()
}

// fields splits s on whitespace; no words is nil.
func fields(s string) []string {
	if f := strings.Fields(s); len(f) > 0 {
		return f
	}
	return nil
}

// EnsureKeys appends "key.<name> = <path>" for every key that path does not
// define yet; existing lines are never changed. A missing file is created.
// It returns the names that were added, sorted.
func EnsureKeys(path string, keys map[string]string) ([]string, error) {
	old, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	have := map[string]bool{}
	for _, l := range strings.Split(string(old), "\n") {
		k, _, ok := strings.Cut(stripComment(l), "=")
		if ok {
			have[strings.ToLower(strings.TrimSpace(k))] = true
		}
	}
	var names []string
	for n := range keys {
		if !have["key."+strings.ToLower(n)] {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		return nil, nil
	}
	var b strings.Builder
	b.Write(old)
	if len(old) > 0 && !strings.HasSuffix(string(old), "\n") {
		b.WriteString("\n")
	}
	for _, n := range names {
		fmt.Fprintf(&b, "key.%s = %s\n", n, keys[n])
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return names, os.WriteFile(path, []byte(b.String()), 0o600)
}
