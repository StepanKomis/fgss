// SPDX-License-Identifier: Apache-2.0

package inventory

import (
	"sort"
	"strings"
)

// Search returns the hosts matching query, best match first. The query is
// split on whitespace and every term must appear (case-insensitively) in the
// alias, hostname or user. An empty query matches everything.
//
// Ranking: exact alias, alias prefix, alias substring, then matches that are
// only in hostname/user; ties keep alphabetical order.
func Search(hosts []Host, query string) []Host {
	terms := strings.Fields(strings.ToLower(query))
	type scored struct {
		h     Host
		score int
	}
	var out []scored
	for _, h := range hosts {
		if s, ok := score(h, terms); ok {
			out = append(out, scored{h, s})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].score < out[j].score })
	res := make([]Host, len(out))
	for i, s := range out {
		res[i] = s.h
	}
	return res
}

// score is lower for better matches.
func score(h Host, terms []string) (int, bool) {
	alias := strings.ToLower(h.Alias)
	other := strings.ToLower(h.HostName + " " + h.User)
	total := 0
	for _, t := range terms {
		switch {
		case alias == t:
			total += 0
		case strings.HasPrefix(alias, t):
			total += 1
		case strings.Contains(alias, t):
			total += 2
		case strings.Contains(other, t):
			total += 3
		default:
			return 0, false
		}
	}
	return total, true
}

// Resolve maps what the user typed to a connection target.
//
//   - user@host, or an exact alias: returned unchanged.
//   - a part of exactly one inventory name: that alias.
//   - several candidates: ok is false and matches lists them.
//   - no candidates: returned unchanged (it may be a plain hostname).
func Resolve(hosts []Host, arg string) (target string, matches []Host, ok bool) {
	if strings.Contains(arg, "@") {
		return arg, nil, true
	}
	for _, h := range hosts {
		if h.Alias == arg {
			return arg, nil, true
		}
	}
	m := Search(hosts, arg)
	switch len(m) {
	case 0:
		return arg, nil, true
	case 1:
		return m[0].Alias, m, true
	}
	return "", m, false
}
