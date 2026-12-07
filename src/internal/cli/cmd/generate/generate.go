// SPDX-License-Identifier: Apache-2.0

// Package generate implements `fgss generate`: build hosts.inv from an ssh
// config. Package add reuses Import for a single host.
package generate

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/StepanKomis/fgss/src/internal/cli/exit"
	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
	"github.com/StepanKomis/fgss/src/internal/config"
	"github.com/StepanKomis/fgss/src/internal/inventory"
)

// Result is what Import did.
type Result struct {
	Added   []string
	Exists  []string // already in hosts.inv, left untouched
	Jump    []string // skipped: reached through a jump host
	Missing []string // asked for by name but not in the ssh config
	Keys    []string // key.<name> lines added to fgss.conf
}

// Import copies hosts of the ssh config at sshPath into the inventory file
// invPath. only restricts it to those aliases (nil = all). Hosts already in
// the inventory are never changed. New keys are recorded in confPath.
func Import(sshPath, invPath, confPath string, only, groups []string) (Result, error) {
	var res Result
	hosts, err := inventory.LoadFile(sshPath)
	if err != nil {
		return res, err
	}
	byAlias := map[string]inventory.Host{}
	for _, h := range hosts {
		byAlias[h.Alias] = h
	}
	var pick []inventory.Host
	if only == nil {
		pick = hosts
	} else {
		for _, a := range only {
			if h, ok := byAlias[a]; ok {
				pick = append(pick, h)
			} else {
				res.Missing = append(res.Missing, a)
			}
		}
	}
	have, err := inventory.HostNames(invPath)
	if err != nil {
		return res, err
	}
	var blocks []string
	keys := map[string]string{}
	for _, h := range pick {
		switch {
		case have[h.Alias]:
			res.Exists = append(res.Exists, h.Alias)
			continue
		case h.Jump != "":
			res.Jump = append(res.Jump, h.Alias)
			continue
		}
		kn := ""
		if h.IdentityFile != "" {
			kn = inventory.KeyName(h.IdentityFile)
			keys[kn] = h.IdentityFile
		}
		blocks = append(blocks, inventory.FormatHost(h, kn, groups))
		res.Added = append(res.Added, h.Alias)
	}
	if len(blocks) == 0 {
		return res, nil
	}
	if res.Keys, err = config.EnsureKeys(confPath, keys); err != nil {
		return res, err
	}
	return res, inventory.AppendHosts(invPath, blocks)
}

// Report prints the outcome of Import.
func Report(w io.Writer, r Result, invPath string) {
	line := func(label string, v []string) {
		if len(v) > 0 {
			fmt.Fprintf(w, "%s: %s\n", label, strings.Join(v, ", "))
		}
	}
	line("added", r.Added)
	line("already in inventory", r.Exists)
	line("skipped (jump host)", r.Jump)
	line("not in ssh config", r.Missing)
	line("keys added to fgss.conf", r.Keys)
	if len(r.Added) > 0 {
		fmt.Fprintf(w, "written to %s\n", invPath)
	}
}

// Run handles `fgss generate [-i <ssh-config>]`.
func Run(args []string, stdout, stderr io.Writer, log *slog.Logger) int {
	fs := cli_out.NewFlagSet("generate", stderr)
	in := fs.String("i", "", "ssh config to read (default ~/.ssh/config)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exit.OK
		}
		log.Error("invalid generate arguments", "err", err)
		return exit.Usage
	}
	if fs.NArg() > 0 {
		fmt.Fprintln(stderr, "fgss: generate takes no arguments, use -i <file>")
		return exit.Usage
	}
	return Do(*in, nil, nil, stdout, stderr, log)
}

// Do runs Import with the default paths and reports; shared with add.
func Do(sshPath string, only, groups []string, stdout, stderr io.Writer, log *slog.Logger) int {
	if sshPath == "" {
		sshPath = inventory.ConfigPath()
	}
	invPath := inventory.InvPath()
	res, err := Import(sshPath, invPath, config.UserPath(), only, groups)
	log.Info("import", "ssh", sshPath, "inv", invPath, "added", res.Added, "err", err)
	Report(stdout, res, invPath)
	if err != nil {
		fmt.Fprintln(stderr, "fgss:", err)
		return exit.Error
	}
	if len(res.Missing) > 0 {
		return exit.Error
	}
	if len(res.Added) == 0 && only != nil && len(res.Exists) > 0 {
		return exit.Error // add of a host that is already there
	}
	return exit.OK
}
