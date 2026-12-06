// SPDX-License-Identifier: Apache-2.0

package cli_out

import (
	"flag"
	"fmt"
	"io"

	"github.com/StepanKomis/fgss/src/internal/cli/out/logging"
	"github.com/StepanKomis/fgss/src/internal/config"
	"github.com/StepanKomis/fgss/src/internal/plugin"
)

func Usage(w io.Writer) {
	fmt.Fprintf(w, `Usage:
  fgss [options] run [run-options] <host>[,<host>...] <script|path> [script-args...]
  fgss hosts [--ssh] [query...]
  fgss groups [--names] [@group...]
  fgss generate [-i <ssh-config>]
  fgss add [--address a] [--port p] [--user u] [--key k] [--jump j] [--group g1,g2] [<name>]
  fgss remove <host>...
  fgss plugins
  fgss config [--example]
  fgss completion <bash|zsh|fish>
  fgss version

  <host>     @group (from ~/.config/fgss/hosts.inv, see "fgss groups"),
             user@host, an ssh alias from ~/.ssh/config, or a part of one
             alias (must match exactly one host; see "fgss hosts <part>")
             Several hosts: comma-separated, no spaces (web1,web2,db).
  generate copies hosts (hostname, port, user, key) from an ssh config
             (default ~/.ssh/config) into hosts.inv; hosts behind a jump host
             are skipped, hosts already in hosts.inv are never changed.
             add asks for the values of one host (flags skip the questions;
             <name> and --address together run without any).
             remove deletes a host from hosts.inv only.
  <script>   a path, or a name resolved in %s as <name> or <name>.sh
  script-args are passed to the script unchanged, flags included.

Logs (all.log, error.log) are written per user to %s,
and per host to <that dir>/<host>/.

Config (behaviour only; paths are fixed), later overrides earlier:
  %s
  %s
  Options: verbose, log_level, ssh_options, scp_options, remote_tmp_dir,
           keep_remote_file, host_matching
  "fgss config" shows the settings in effect, "fgss config --example" prints
  the documented example file.

Run options (before <host>):
  -j N, --parallel N   run on N hosts at once (default 1: one after another)
  --fail-fast          after the first failing host, do not start the rest

With several hosts every output line is prefixed with [host], stdin is not
forwarded, a failing host does not stop the others (unless --fail-fast), a
summary is printed, and the exit status is 1 if any host failed.

Options:
  -h, --help   show this help
  --version    print the version
  --verbose    enable verbose output
`, plugin.Dir(), logDir(), config.SystemPath, userConfig())
}

// NewFlagSet returns a FlagSet that stops at the first non-flag argument and
// reports errors to w instead of exiting.
func NewFlagSet(name string, w io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(w)
	fs.Usage = func() { Usage(w) }
	return fs
}

// logDir is where this user's logs go; it is only shown in help, so a lookup
// failure just prints a placeholder.
func logDir() string {
	d, err := logging.Dir()
	if err != nil {
		return "/var/log/fgss/<user>"
	}
	return d
}

// userConfig is the per-user config file, with a placeholder if unknown.
func userConfig() string {
	if p := config.UserPath(); p != "" {
		return p
	}
	return "~/.config/fgss/fgss.conf"
}
