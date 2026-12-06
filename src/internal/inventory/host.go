// SPDX-License-Identifier: Apache-2.0

// Package inventory reads the host list from the user's ~/.ssh/config and
// searches it by partial name.
package inventory

// Host is one concrete (non-wildcard) "Host" entry of an ssh config.
type Host struct {
	Alias    string // the name used on the command line
	HostName string // HostName option, may be empty
	User     string // User option, may be empty

	// Fields below come from the fgss inventory (hosts.inv) only.
	InSSH    bool     // alias also exists in ~/.ssh/config
	Inv      bool     // defined in hosts.inv, so fgss builds the ssh options
	Address  string   // IP or name the host really is at; fallback for HostName
	Port     string   // ssh port, empty means ssh's default
	Jump     string   // inventory alias or [user@]host[:port] used as ProxyJump
	Key      string   // named key from fgss.conf (key.<name> = path)
	SSHAlias string   // connection is fully described by ~/.ssh/config
	Groups   []string // groups the host belongs to (own order)
}

// Target is how the host is shown to the user: "user@hostname" when known.
func (h Host) Target() string {
	name := h.HostName
	if name == "" {
		name = h.Address
	}
	if name == "" {
		name = h.Alias
	}
	if h.User != "" {
		return h.User + "@" + name
	}
	return name
}
