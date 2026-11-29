// SPDX-License-Identifier: Apache-2.0

// Package plugin finds the scripts and binaries fgss can run on a host.
package plugin

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// DefaultDir is where packages install the bundled plugins.
const DefaultDir = "/etc/fgss/scripts"

// Dir returns the plugin directory. FGSS_SCRIPTS_DIR overrides the default
// (useful for development).
func Dir() string {
	if d := os.Getenv("FGSS_SCRIPTS_DIR"); d != "" {
		return d
	}
	return DefaultDir
}

func isFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.Mode().IsRegular()
}

// Resolve returns arg as-is when it is an existing file. Otherwise it looks
// in Dir for a file named exactly <arg> (any script or binary) and then for
// <arg>.sh, so installed plugins can be used by name. If nothing matches, arg
// is returned unchanged.
func Resolve(arg string) string {
	if isFile(arg) {
		return arg
	}
	for _, name := range []string{arg, arg + ".sh"} {
		if p := filepath.Join(Dir(), name); isFile(p) {
			return p
		}
	}
	return arg
}

// List returns the names of the plugins in Dir, sorted, as they can be given
// to Resolve: a trailing ".sh" is dropped (Resolve adds it back).
func List() []string {
	entries, err := os.ReadDir(Dir())
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if !isFile(filepath.Join(Dir(), e.Name())) {
			continue
		}
		names = append(names, strings.TrimSuffix(e.Name(), ".sh"))
	}
	sort.Strings(names)
	return names
}

// Local returns the runnable files in dir that Resolve would accept as given
// (executables and *.sh scripts; no directories, no dotfiles), sorted.
func Local(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		n := e.Name()
		if strings.HasPrefix(n, ".") {
			continue
		}
		fi, err := os.Stat(filepath.Join(dir, n)) // follows symlinks
		if err != nil || !fi.Mode().IsRegular() {
			continue
		}
		if fi.Mode().Perm()&0o111 != 0 || strings.HasSuffix(n, ".sh") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names
}
