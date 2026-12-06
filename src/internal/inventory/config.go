// SPDX-License-Identifier: Apache-2.0

package inventory

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ConfigPath returns the ssh config to read. FGSS_SSH_CONFIG overrides the
// default ~/.ssh/config (useful for development and tests).
func ConfigPath() string {
	if p := os.Getenv("FGSS_SSH_CONFIG"); p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".ssh", "config")
}

// Load reads the inventory from the default config. A missing config is an
// empty inventory, not an error.
func Load() ([]Host, error) {
	p := ConfigPath()
	if p == "" {
		return nil, nil
	}
	return LoadFile(p)
}

// LoadFile parses the ssh config at path, following Include directives.
// Hosts are returned sorted by alias, first definition of an alias wins
// (as in ssh itself).
func LoadFile(path string) ([]Host, error) {
	p := &parser{baseDir: filepath.Dir(path), seen: map[string]*Host{}}
	if err := p.file(path, 0); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	hosts := make([]Host, 0, len(p.seen))
	for _, h := range p.seen {
		hosts = append(hosts, *h)
	}
	sort.Slice(hosts, func(i, j int) bool { return hosts[i].Alias < hosts[j].Alias })
	return hosts, nil
}

const maxIncludeDepth = 8

type parser struct {
	baseDir string // relative Include paths are resolved against this
	seen    map[string]*Host
}

func (p *parser) file(path string, depth int) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var current []*Host // hosts of the Host line we are inside
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		key, val := splitOption(sc.Text())
		switch strings.ToLower(key) {
		case "host":
			current = current[:0]
			var names []string
			var created []*Host
			for _, pat := range strings.Fields(val) {
				if strings.ContainsAny(pat, "*?!") {
					continue // wildcard/negated patterns are not hosts
				}
				names = append(names, pat)
				h, ok := p.seen[pat]
				if !ok {
					h = &Host{Alias: pat}
					p.seen[pat] = h
					current = append(current, h)
					created = append(created, h)
				}
				// A repeated alias keeps its first definition: it is
				// not added to current, so later options cannot
				// override it.
			}
			for _, h := range created {
				h.Names = names
			}
		case "match":
			current = current[:0]
		case "hostname":
			for _, h := range current {
				if h.HostName == "" {
					h.HostName = val
				}
			}
		case "user":
			for _, h := range current {
				if h.User == "" {
					h.User = val
				}
			}
		case "port":
			for _, h := range current {
				if h.Port == "" {
					h.Port = val
				}
			}
		case "identityfile":
			for _, h := range current {
				if h.IdentityFile == "" {
					h.IdentityFile = val
				}
			}
		case "proxyjump", "proxycommand":
			for _, h := range current {
				if h.Jump == "" {
					h.Jump = val
				}
			}
		case "include":
			if depth >= maxIncludeDepth {
				continue
			}
			for _, pat := range strings.Fields(val) {
				p.include(pat, depth+1)
			}
		}
	}
	return sc.Err()
}

func (p *parser) include(pattern string, depth int) {
	if strings.HasPrefix(pattern, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			pattern = filepath.Join(home, pattern[2:])
		}
	} else if !filepath.IsAbs(pattern) {
		pattern = filepath.Join(p.baseDir, pattern)
	}
	matches, _ := filepath.Glob(pattern)
	for _, m := range matches {
		_ = p.file(m, depth) // an unreadable include is skipped, like ssh -G would warn
	}
}

// splitOption splits a config line into keyword and value. Both "Key value"
// and "Key=value" are valid; comments and blank lines give an empty key.
func splitOption(line string) (key, val string) {
	line = strings.TrimSpace(line)
	if line == "" || line[0] == '#' {
		return "", ""
	}
	i := strings.IndexAny(line, " \t=")
	if i < 0 {
		return line, ""
	}
	key = line[:i]
	val = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line[i:]), "="))
	if j := strings.Index(val, " #"); j >= 0 { // trailing comment
		val = strings.TrimSpace(val[:j])
	}
	return key, strings.Trim(val, `"`)
}
