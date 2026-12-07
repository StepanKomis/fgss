// SPDX-License-Identifier: Apache-2.0

// Package inventory reads the host list from the user's ~/.ssh/config and
// searches it by partial name.
package inventory

import "strings"

// Host is one concrete (non-wildcard) "Host" entry of an ssh config.
type Host struct {
	Alias    string // the name used on the command line
	HostName string // HostName option, may be empty
	User     string // User option, may be empty

	// Fields below come from the fgss inventory (hosts.inv) only.
	IdentityFile string   // first IdentityFile of the ssh config entry
	Names        []string // all concrete aliases of the same ssh "Host" line, in order (includes Alias)
	InSSH        bool     // alias also exists in ~/.ssh/config
	Inv          bool     // defined in hosts.inv, so fgss builds the ssh options
	Address      string   // IP or name the host really is at; fallback for HostName
	Port         string   // ssh port, empty means ssh's default
	Jump         string   // inventory alias or [user@]host[:port] used as ProxyJump
	Key          string   // named key from fgss.conf (key.<name> = path)
	SSHAlias     string   // connection is fully described by ~/.ssh/config
	Groups       []string // groups the host belongs to (own order)
}

// Dest is the machine part of Target: HostName, else Address, else the alias.
func (h Host) Dest() string {
	if h.HostName != "" {
		return h.HostName
	}
	if h.Address != "" {
		return h.Address
	}
	return h.Alias
}

// Target is how the host is shown to the user: "user@hostname" when known.
func (h Host) Target() string {
	if h.User != "" {
		return h.User + "@" + h.Dest()
	}
	return h.Dest()
}

// Label is how the host is listed: the aliases of its ssh "Host" line joined
// with "/" ("web4/web4.iinfo.cz"), or just the alias.
func (h Host) Label() string {
	if len(h.Names) > 1 {
		return strings.Join(h.Names, "/")
	}
	return h.Alias
}
