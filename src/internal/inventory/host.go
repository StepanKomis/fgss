// SPDX-License-Identifier: Apache-2.0

// Package inventory reads the host list from the user's ~/.ssh/config and
// searches it by partial name.
package inventory

// Host is one concrete (non-wildcard) "Host" entry of an ssh config.
type Host struct {
	Alias    string // the name used on the command line
	HostName string // HostName option, may be empty
	User     string // User option, may be empty
}

// Target is how the host is shown to the user: "user@hostname" when known.
func (h Host) Target() string {
	name := h.HostName
	if name == "" {
		name = h.Alias
	}
	if h.User != "" {
		return h.User + "@" + name
	}
	return name
}
