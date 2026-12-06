// SPDX-License-Identifier: Apache-2.0

package inventory

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Conn is how to reach one host: the destination argument for ssh/scp and
// the extra options in front of it.
type Conn struct {
	Dest string
	Opts []string
}

// Conn builds the connection for the host with this alias. Hosts that come
// only from the ssh config (and ssh_alias hosts) are left to ssh itself:
// Dest is the alias and there are no options. keys maps key names to paths.
func (inv Inventory) Conn(alias string, keys map[string]string) (Conn, error) {
	h, ok := inv.find(alias)
	if !ok || !h.Inv || h.SSHAlias != "" {
		if ok && h.SSHAlias != "" {
			return Conn{Dest: h.SSHAlias}, nil
		}
		return Conn{Dest: alias}, nil
	}
	c := Conn{Dest: inv.dest(h)}
	if h.Port != "" {
		c.Opts = append(c.Opts, "-o", "Port="+h.Port)
	}
	if h.User != "" {
		c.Opts = append(c.Opts, "-o", "User="+h.User)
	}
	if h.Key != "" {
		path, ok := keys[h.Key]
		if !ok {
			return Conn{}, fmt.Errorf("host %s: key %q is not defined (add key.%s = <path> to fgss.conf)", alias, h.Key, h.Key)
		}
		c.Opts = append(c.Opts, "-i", expandHome(path), "-o", "IdentitiesOnly=yes")
	}
	if h.Jump != "" {
		c.Opts = append(c.Opts, "-o", "ProxyJump="+inv.jumpSpec(h.Jump))
	}
	return c, nil
}

// jumpSpec turns an inventory alias into [user@]host[:port]; anything else
// (user@host:port, an ssh config alias) is passed to ssh unchanged.
func (inv Inventory) jumpSpec(j string) string {
	h, ok := inv.find(j)
	if !ok {
		return j
	}
	if !h.Inv {
		return h.Alias
	}
	if h.SSHAlias != "" {
		return h.SSHAlias
	}
	s := inv.dest(h)
	if h.User != "" {
		s = h.User + "@" + s
	}
	if h.Port != "" {
		s += ":" + h.Port
	}
	return s
}

// dest is what ssh connects to. A host that is also in ~/.ssh/config and
// names no hostname of its own is reached by its alias, so ssh keeps the
// user, key and HostName from that config; address is then only a reference.
func (inv Inventory) dest(h Host) string {
	if h.InSSH && h.HostName == "" {
		return h.Alias
	}
	return first(h.HostName, h.Address, h.Alias)
}

func (inv Inventory) find(alias string) (Host, bool) {
	for _, h := range inv.Hosts {
		if h.Alias == alias {
			return h, true
		}
	}
	return Host{}, false
}

// Expand returns the aliases of the members of @group (arg includes the @),
// sorted. @all is every host. An unknown or empty group is an error that
// lists the groups that exist.
func (inv Inventory) Expand(arg string) ([]string, error) {
	name := strings.TrimPrefix(arg, "@")
	var out []string
	for _, h := range inv.Hosts {
		if name == "all" {
			out = append(out, h.Alias)
			continue
		}
		for _, g := range h.Groups {
			if g == name {
				out = append(out, h.Alias)
				break
			}
		}
	}
	if len(out) > 0 {
		return out, nil
	}
	if _, ok := inv.Groups[name]; ok {
		return nil, fmt.Errorf("group %s has no hosts", arg)
	}
	names := make([]string, 0, len(inv.Groups))
	for g := range inv.Groups {
		names = append(names, "@"+g)
	}
	sort.Strings(names)
	return nil, fmt.Errorf("unknown group %s (known: %s)", arg, strings.Join(append(names, "@all"), ", "))
}

func first(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}

func expandHome(p string) string {
	if rest, ok := strings.CutPrefix(p, "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, rest)
		}
	}
	return p
}
