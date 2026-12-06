// SPDX-License-Identifier: Apache-2.0

// Package add implements `fgss add`: an interactive form that creates one
// host in hosts.inv.
package add

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"

	"github.com/StepanKomis/fgss/src/internal/cli/exit"
	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
	"github.com/StepanKomis/fgss/src/internal/config"
	"github.com/StepanKomis/fgss/src/internal/inventory"
)

var errAborted = errors.New("aborted")

// form reads answers line by line.
type form struct {
	in  *bufio.Reader
	out io.Writer
}

// ask prints "label [def]: " and returns the answer. An empty answer gives
// def. A required field (empty def) and a failing check ask again.
func (f *form) ask(label, def string, required bool, check func(string) error) (string, error) {
	for {
		if def != "" {
			fmt.Fprintf(f.out, "%s [%s]: ", label, def)
		} else if required {
			fmt.Fprintf(f.out, "%s: ", label)
		} else {
			fmt.Fprintf(f.out, "%s []: ", label)
		}
		line, err := f.in.ReadString('\n')
		if err != nil && line == "" {
			fmt.Fprintln(f.out)
			return "", errAborted
		}
		v := strings.TrimSpace(line)
		if v == "" {
			v = def
		}
		if v == "" && required {
			fmt.Fprintln(f.out, "  required")
			continue
		}
		if v != "" && check != nil {
			if err := check(v); err != nil {
				fmt.Fprintln(f.out, " ", err)
				continue
			}
		}
		return v, nil
	}
}

func checkName(have map[string]bool) func(string) error {
	return func(v string) error {
		if strings.ContainsAny(v, " \t[]#,@") {
			return errors.New("name must not contain spaces or []#,@")
		}
		if have[v] {
			return fmt.Errorf("%s is already in hosts.inv", v)
		}
		return nil
	}
}

func checkAddress(v string) error {
	if strings.ContainsAny(v, " \t") {
		return errors.New("address must not contain spaces")
	}
	return nil
}

func checkPort(v string) error {
	if n, err := strconv.Atoi(v); err != nil || n < 1 || n > 65535 {
		return errors.New("port must be a number 1-65535")
	}
	return nil
}

func isPath(v string) bool { return strings.ContainsAny(v, "/") || strings.HasPrefix(v, "~") }

func expand(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			return h + p[1:]
		}
	}
	return p
}

func splitGroups(s string) []string {
	var out []string
	for _, g := range strings.Split(s, ",") {
		if g = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(g), "@")); g != "" {
			out = append(out, g)
		}
	}
	return out
}

// Run handles `fgss add [flags] [<name>]`.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer, log *slog.Logger) int {
	fs := cli_out.NewFlagSet("add", stderr)
	address := fs.String("address", "", "hostname or IP")
	port := fs.String("port", "", "ssh port")
	user := fs.String("user", "", "ssh user")
	key := fs.String("key", "", "key name from fgss.conf, or a path to a private key")
	jump := fs.String("jump", "", "jump host (inventory host or [user@]host[:port])")
	group := fs.String("group", "", "comma-separated groups")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exit.OK
		}
		log.Error("invalid add arguments", "err", err)
		return exit.Usage
	}
	if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "fgss: add creates one host: fgss add [flags] [<name>]")
		return exit.Usage
	}
	name := fs.Arg(0)

	invPath := inventory.InvPath()
	have, err := inventory.HostNames(invPath)
	if err != nil {
		fmt.Fprintln(stderr, "fgss:", err)
		return exit.Error
	}
	keys := config.Load().Config.Keys
	batch := name != "" && *address != ""
	f := &form{in: bufio.NewReader(stdin), out: stdout}

	if batch {
		if err := checkName(have)(name); err != nil {
			fmt.Fprintln(stderr, "fgss:", err)
			return exit.Error
		}
		if *port != "" {
			if err := checkPort(*port); err != nil {
				fmt.Fprintln(stderr, "fgss:", err)
				return exit.Usage
			}
		}
	} else if err := interview(f, have, keys, &name, address, port, user, key, jump, group); err != nil {
		if errors.Is(err, errAborted) {
			fmt.Fprintln(stderr, "fgss: aborted, nothing written")
			return exit.Error
		}
		fmt.Fprintln(stderr, "fgss:", err)
		return exit.Error
	}

	h := inventory.Host{Alias: name, HostName: *address, Port: *port, User: *user, Jump: *jump}
	keyName, keyPath := *key, ""
	if isPath(keyName) {
		keyPath = expand(keyName)
		keyName = inventory.KeyName(keyPath)
	}
	groups := splitGroups(*group)
	block := inventory.FormatHost(h, keyName, groups)
	if !batch {
		fmt.Fprintf(stdout, "\n%s\n", block)
		ans, err := f.ask("Write to "+invPath+"? (y/n)", "y", false, nil)
		if err != nil || !strings.HasPrefix(strings.ToLower(ans), "y") {
			fmt.Fprintln(stderr, "fgss: aborted, nothing written")
			return exit.Error
		}
	}
	var added []string
	if keyPath != "" {
		if added, err = config.EnsureKeys(config.UserPath(), map[string]string{keyName: keyPath}); err != nil {
			fmt.Fprintln(stderr, "fgss:", err)
			return exit.Error
		}
	} else if keyName != "" {
		if _, ok := keys[keyName]; !ok {
			fmt.Fprintf(stderr, "fgss: warning: key.%s is not defined in fgss.conf\n", keyName)
		}
	}
	if err := inventory.AppendHosts(invPath, []string{block}); err != nil {
		fmt.Fprintln(stderr, "fgss:", err)
		return exit.Error
	}
	log.Info("add", "host", name, "inv", invPath)
	if len(added) > 0 {
		fmt.Fprintf(stdout, "key.%s added to fgss.conf\n", keyName)
	}
	fmt.Fprintf(stdout, "added: %s\nwritten to %s\n", name, invPath)
	return exit.OK
}

// interview asks for every value not already given by a flag.
func interview(f *form, have map[string]bool, keys map[string]string,
	name, address, port, user, key, jump, group *string) error {
	var err error
	if *name == "" {
		if *name, err = f.ask("Host name (alias)", "", true, checkName(have)); err != nil {
			return err
		}
	} else if err = checkName(have)(*name); err != nil {
		return err
	}
	if *address == "" {
		if *address, err = f.ask("Address / hostname", "", true, checkAddress); err != nil {
			return err
		}
	}
	if *port == "" {
		if *port, err = f.ask("Port", "22", false, checkPort); err != nil {
			return err
		}
		if *port == "22" {
			*port = "" // default, not worth a line in hosts.inv
		}
	}
	if *user == "" {
		if *user, err = f.ask("User", "", false, nil); err != nil {
			return err
		}
	}
	if *key == "" {
		label := "SSH key (name from fgss.conf or path)"
		if len(keys) == 0 {
			label = "SSH key (path to private key)"
		}
		if *key, err = f.ask(label, "", false, nil); err != nil {
			return err
		}
	}
	if *jump == "" {
		if *jump, err = f.ask("Jump host", "", false, nil); err != nil {
			return err
		}
	}
	if *group == "" {
		if *group, err = f.ask("Groups (comma separated)", "", false, nil); err != nil {
			return err
		}
	}
	return nil
}
