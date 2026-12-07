// SPDX-License-Identifier: Apache-2.0

package inventory

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var unsafeKey = regexp.MustCompile(`[^A-Za-z0-9_-]`)

// KeyName is the fgss key name for an IdentityFile: its file name without
// the directory and without a ".pub"/".pem" suffix ("~/.ssh/id_ed25519" ->
// "id_ed25519").
func KeyName(identityFile string) string {
	n := filepath.Base(identityFile)
	n = strings.TrimSuffix(strings.TrimSuffix(n, ".pub"), ".pem")
	return unsafeKey.ReplaceAllString(n, "_")
}

// FormatHost renders the [host] block for h. Only hostname, port, user, jump and
// key (named keyName) are copied.
func FormatHost(h Host, keyName string, groups []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "[host %s]\n", h.Alias)
	w := func(k, v string) {
		if v != "" {
			fmt.Fprintf(&b, "%-8s = %s\n", k, v)
		}
	}
	w("hostname", h.HostName)
	w("port", h.Port)
	w("user", h.User)
	w("jump", h.Jump)
	w("key", keyName)
	w("groups", strings.Join(groups, ", "))
	return b.String()
}

// writeAtomic replaces path with data through a temp file and rename, mode
// 0600, creating the directory if needed.
func writeAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".hosts.inv-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// AppendHosts adds the blocks to the end of the inventory file (created if
// missing), separated by a blank line. Existing content is kept as is.
func AppendHosts(path string, blocks []string) error {
	old, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var b strings.Builder
	b.Write(old)
	if len(old) > 0 && !strings.HasSuffix(string(old), "\n") {
		b.WriteString("\n")
	}
	for _, blk := range blocks {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(blk)
	}
	return writeAtomic(path, []byte(b.String()))
}

// HostNames returns the aliases of the [host] sections of the file; a
// missing file has none.
func HostNames(path string) (map[string]bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]bool{}, nil
		}
		return nil, err
	}
	out := map[string]bool{}
	for _, l := range strings.Split(string(data), "\n") {
		if name, ok := hostHeader(l); ok {
			out[name] = true
		}
	}
	return out, nil
}

// hostHeader reports the alias if line is a "[host NAME]" header.
func hostHeader(line string) (string, bool) {
	line = strings.TrimSpace(line)
	inner, ok := strings.CutSuffix(strings.TrimPrefix(line, "["), "]")
	if !ok || !strings.HasPrefix(line, "[") {
		return "", false
	}
	kind, name, _ := strings.Cut(strings.TrimSpace(inner), " ")
	name = strings.TrimSpace(name)
	return name, kind == "host" && name != ""
}

// RemoveHost deletes the [host alias] section: from its header up to the
// next section header (comments directly above a header belong to that
// header). It reports whether the host was there.
func RemoveHost(path, alias string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	lines := strings.SplitAfter(string(data), "\n")
	start := -1
	for i, l := range lines {
		if name, ok := hostHeader(l); ok && name == alias {
			start = i
			break
		}
	}
	if start < 0 {
		return false, nil
	}
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "[") {
			end = i
			break
		}
	}
	// Comment lines right above the next header describe that header.
	for end-1 > start && strings.HasPrefix(strings.TrimSpace(lines[end-1]), "#") {
		end--
	}
	// Comments directly above the header describe this host.
	for start > 0 && strings.HasPrefix(strings.TrimSpace(lines[start-1]), "#") {
		start--
	}
	// Removing the last section also drops the blank line before it.
	if end >= len(lines) && start > 0 && strings.TrimSpace(lines[start-1]) == "" {
		start--
	}
	rest := append(append([]string{}, lines[:start]...), lines[end:]...)
	return true, writeAtomic(path, []byte(strings.Join(rest, "")))
}
