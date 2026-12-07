// SPDX-License-Identifier: Apache-2.0

package inventory

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Group holds the defaults a group gives to its members.
type Group struct {
	Name string
	Key  string
	Port string
	User string
	Jump string
}

// Inventory is the ssh config hosts plus the fgss inventory (hosts.inv).
type Inventory struct {
	Hosts  []Host           // sorted by alias; hosts.inv wins over ssh config
	Groups map[string]Group // groups declared in hosts.inv
}

// InvPath returns the inventory file. FGSS_INVENTORY overrides the default
// ~/.config/fgss/hosts.inv.
func InvPath() string {
	if p := os.Getenv("FGSS_INVENTORY"); p != "" {
		return p
	}
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "fgss", "hosts.inv")
}

// InvError is a problem with hosts.inv itself (as opposed to the ssh config).
type InvError struct{ Err error }

func (e *InvError) Error() string { return e.Err.Error() }
func (e *InvError) Unwrap() error { return e.Err }

// LoadInventory returns the hosts fgss works with. When hosts.inv exists it
// is the only source: the ssh config is not read (it is only an input for
// `fgss generate` and `fgss add`). Without a hosts.inv it falls back to the
// ssh config, so fgss still works before an inventory is generated.
// A broken hosts.inv is an *InvError: running against a half-read inventory
// could hit the wrong machines.
func LoadInventory() (Inventory, error) {
	if p := InvPath(); p != "" {
		f, err := os.Open(p)
		switch {
		case err == nil:
			defer f.Close()
			hosts, groups, perr := ParseInv(f)
			if perr != nil {
				return Inventory{}, &InvError{fmt.Errorf("%s: %w", p, perr)}
			}
			return Merge(Inventory{}, hosts, groups), nil
		case !os.IsNotExist(err):
			return Inventory{}, &InvError{err}
		}
	}
	hosts, err := Load()
	return Inventory{Hosts: hosts}, err
}

// Merge adds the inventory hosts to base; on a clashing alias hosts.inv wins.
func Merge(base Inventory, hosts []Host, groups map[string]Group) Inventory {
	byAlias := map[string]Host{}
	for _, h := range base.Hosts {
		byAlias[h.Alias] = h
	}
	for _, h := range hosts {
		if _, ok := byAlias[h.Alias]; ok {
			h.InSSH = true
		}
		byAlias[h.Alias] = h
	}
	out := Inventory{Groups: groups}
	for _, h := range byAlias {
		out.Hosts = append(out.Hosts, h)
	}
	sort.Slice(out.Hosts, func(i, j int) bool { return out.Hosts[i].Alias < out.Hosts[j].Alias })
	return out
}

// ParseInv reads hosts.inv:
//
//	[group NAME]   key/port/user/jump = defaults for members
//	[host NAME]    hostname, address, port, user, jump, key, ssh_alias, groups
//
// Other sections and keys (desc, mutable, parallel, ...) are ignored. Group
// defaults are merged into the hosts: the host's own value wins, otherwise
// the first of its groups that sets it.
func ParseInv(r io.Reader) ([]Host, map[string]Group, error) {
	var (
		hosts  []*Host
		groups = map[string]Group{}
		cur    *Host
		curG   *Group
		seen   = map[string]bool{}
	)
	flushG := func() {
		if curG != nil {
			groups[curG.Name] = *curG
			curG = nil
		}
	}
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || line[0] == '#' {
			continue
		}
		if line[0] == '[' {
			flushG()
			cur = nil
			inner, ok := strings.CutSuffix(strings.TrimPrefix(line, "["), "]")
			if !ok {
				return nil, nil, fmt.Errorf("line %d: bad section %q", n, line)
			}
			kind, name, _ := strings.Cut(strings.TrimSpace(inner), " ")
			name = strings.TrimSpace(name)
			switch kind {
			case "host", "group":
				if name == "" {
					return nil, nil, fmt.Errorf("line %d: [%s] needs a name", n, kind)
				}
				if seen[kind+" "+name] {
					return nil, nil, fmt.Errorf("line %d: duplicate %s %q", n, kind, name)
				}
				seen[kind+" "+name] = true
			}
			switch kind {
			case "host":
				cur = &Host{Alias: name, Inv: true}
				hosts = append(hosts, cur)
			case "group":
				if name == "all" || name == "ungrouped" {
					return nil, nil, fmt.Errorf("line %d: group %q is reserved", n, name)
				}
				curG = &Group{Name: name}
			}
			continue
		}
		key, val := splitOption(line)
		if key == "" {
			continue
		}
		key = strings.ToLower(key)
		if cur == nil && curG == nil {
			continue // unknown section
		}
		if key == "port" {
			if p, err := strconv.Atoi(val); err != nil || p < 1 || p > 65535 {
				return nil, nil, fmt.Errorf("line %d: bad port %q", n, val)
			}
		}
		switch {
		case cur != nil:
			switch key {
			case "hostname":
				cur.HostName = val
			case "address":
				cur.Address = val
			case "port":
				cur.Port = val
			case "user":
				cur.User = val
			case "jump":
				cur.Jump = val
			case "key":
				cur.Key = val
			case "ssh_alias":
				cur.SSHAlias = val
			case "groups":
				for _, g := range strings.Split(val, ",") {
					if g = strings.TrimSpace(g); g != "" {
						cur.Groups = append(cur.Groups, g)
					}
				}
			}
		case curG != nil:
			switch key {
			case "key":
				curG.Key = val
			case "port":
				curG.Port = val
			case "user":
				curG.User = val
			case "jump":
				curG.Jump = val
			}
		}
	}
	flushG()
	if err := sc.Err(); err != nil {
		return nil, nil, err
	}

	out := make([]Host, 0, len(hosts))
	for _, h := range hosts {
		for _, gn := range h.Groups {
			g, ok := groups[gn]
			if !ok {
				groups[gn] = Group{Name: gn} // used but not declared
				continue
			}
			fill(&h.Key, g.Key)
			fill(&h.Port, g.Port)
			fill(&h.User, g.User)
			fill(&h.Jump, g.Jump)
		}
		out = append(out, *h)
	}
	linkAliases(out)
	return out, groups, nil
}

// linkAliases sets Names on [host] sections that describe the same
// connection (same destination, user, port, jump, key, ssh_alias and groups),
// so `fgss generate` output - one section per alias of an ssh "Host" line -
// is listed as "web1/web1.iinfo.cz" like the ssh config hosts are.
// Names keep the file order.
func linkAliases(hosts []Host) {
	byConn := map[string][]int{}
	var order []string
	for i, h := range hosts {
		k := strings.Join([]string{h.Dest(), h.User, h.Port, h.Jump, h.Key, h.SSHAlias,
			strings.Join(h.Groups, ",")}, "\x00")
		if _, ok := byConn[k]; !ok {
			order = append(order, k)
		}
		byConn[k] = append(byConn[k], i)
	}
	for _, k := range order {
		idx := byConn[k]
		if len(idx) < 2 {
			continue
		}
		names := make([]string, len(idx))
		for j, i := range idx {
			names[j] = hosts[i].Alias
		}
		for _, i := range idx {
			hosts[i].Names = names
		}
	}
}

func fill(dst *string, v string) {
	if *dst == "" {
		*dst = v
	}
}
