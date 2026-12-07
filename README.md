# FGSS

**F**inally **G**ood **S**ecure **S**hell

Push a local script (or binary) to a remote host over `ssh`/`scp`, run it
there, and clean up afterwards. It uses the system `ssh` and `scp`, so your
`~/.ssh/config` (aliases, keys, jump hosts) just works.

## Installation

fgss needs an OpenSSH client at runtime (and Go to build it).

**Arch Linux** (AUR):

```sh
yay -S fgss                # or any other AUR helper
```

**Debian / Ubuntu** (no repository package yet, build the `.deb` yourself):

```sh
git clone https://github.com/StepanKomis/fgss
cd fgss
dpkg-buildpackage -us -uc
sudo apt install ../fgss_*.deb
```

**Any Linux**, from source:

```sh
git clone https://github.com/StepanKomis/fgss
cd fgss
sudo make install
```

See [Building and installing](#building-and-installing) for what gets
installed and where.

## Usage

```
fgss [options] run [run-options] <host>[,<host>...] <script|path> [script-args...]
fgss hosts [--names|--desc] [query...]
fgss plugins [--desc] [query...]
fgss config [--example]
fgss completion <bash|zsh|fish>
fgss version
```

- `<host>` – `user@host`, an alias from `~/.ssh/config`, or a part of one
  alias (see [Inventory](#inventory)).
- `<script>` – a path, or a plugin name resolved in the plugin directory as
  `<name>` or `<name>.sh`.
- `script-args` – passed to the script unchanged, flags included, and safely
  quoted for the remote shell.

Options:

| Option          | Description              |
| --------------- | ------------------------ |
| `-h`, `--help`  | show help                |
| `--version`     | print the version        |
| `--verbose`     | verbose output and debug logging |

### Examples

```sh
# run a bundled plugin on a host from your ssh config
fgss run myserver health

# run a local script with arguments
fgss run user@10.0.0.5 ./deploy.sh --env staging "some value"
```

### How it works

1. The file is uploaded with `scp` to an unpredictable path
   (`/tmp/fgss-<random>-<name>`), so other users on the host cannot
   pre-create it.
2. It is made executable and run over `ssh` with your arguments.
3. The file is removed afterwards, whatever the exit status.

The script's stdout/stderr are passed through, and its exit status is
reported (`script exited with status N`). Connection problems are reported
separately.

## Inventory

### Groups (`hosts.inv`)

Optional `~/.config/fgss/hosts.inv` (`FGSS_INVENTORY` overrides the path)
defines groups and per-host connection settings. `fgss run @staging health`
runs on every member of the group `staging`; `@all` is every host.

```ini
[group staging]
key = deploy_ed          # named key, defined as key.deploy_ed = <path> in fgss.conf

[host web1]
hostname = web1.example.com
port     = 2222
user     = deploy
groups   = staging

[host web2]
address = 192.0.2.7      # used when there is no hostname
jump    = web1           # another inventory host, or [user@]host[:port]
groups  = staging
```

Once `hosts.inv` exists it is the **only** host source for `hosts`, `run`,
`groups` and completion; `~/.ssh/config` is just the input of `generate`
(`fgss hosts --ssh` lists it). Without a `hosts.inv`, fgss falls back to the
ssh config. A host value wins over the group's.

```sh
fgss groups [--names] [@group...]   # list groups and members
fgss generate [-i <ssh-config>]     # copy hosts from ~/.ssh/config (or the file) into hosts.inv
fgss add [flags] [<name>]           # interactive form that creates one host
fgss remove <host>...               # delete hosts from hosts.inv
```

`generate` copies `hostname`, `port`, `user` and the `IdentityFile` (as a
named key, `key.<name>` is appended to your `fgss.conf`). Hosts behind
`ProxyJump`/`ProxyCommand` are skipped. Existing `hosts.inv` entries are never
changed, so `generate` can be re-run to pick up new hosts.

`add` asks for one host at a time, like `ssh-keygen`: name, address, port
(`22`), user, key (a name from `fgss.conf` or a path, which is recorded as
`key.<name>`), jump host and groups, shows the `[host]` block and writes it
after confirmation. Flags (`--address --port --user --key --jump --group`)
answer questions in advance; `fgss add web9 --address 192.0.2.9` runs without
any prompt, so it works in scripts.

### ssh config

The host inventory is your `~/.ssh/config` (`FGSS_SSH_CONFIG` overrides the
path). Every concrete `Host` entry is a host; wildcard (`*`, `?`) and negated
(`!`) patterns are skipped, and `Include` files are followed. `HostName` and
`User` are shown next to the alias.

```sh
fgss hosts              # list all hosts: aliases (a/b when one Host line has several), user, host
fgss hosts prod web     # hosts matching every term
```

Search is a case-insensitive substring match on the alias, `HostName` and
`User`; exact and prefix matches on the alias come first.

`run` also accepts a part of a name: if it matches exactly one host, that
host is used (and announced on stderr, so a typo never silently picks
another one). If several match they are listed and nothing runs. Set
`host_matching = false` in the config to turn this off. An exact
alias or `user@host` is never rewritten, and a name with no match goes to
`ssh` unchanged.

```sh
fgss run stag health     # -> fgss: using host web-staging
fgss run prod health     # -> fgss: "prod" matches several hosts: ...
```

### Several hosts

Give a comma-separated list (no spaces) to run the same script on many hosts.
Each entry is resolved like a single host, and nothing runs if any entry is
ambiguous. Duplicates are dropped.

```sh
fgss run web1,web2,db health            # one after another
fgss run -j 3 web1,web2,db health       # three at a time
fgss run --fail-fast web1,web2 deploy   # stop starting hosts after a failure
```

- Output lines are prefixed with `[host]`, each host in its own color when
  output is a terminal (`NO_COLOR` turns it off); stdin is not forwarded.
- Hosts run one after another by default, so ssh passphrase and host-key
  prompts still work. `-j N` runs up to `N` at once.
- A failing host does not stop the others unless `--fail-fast` is given. A
  summary is printed at the end and the exit status is 1 if any host failed.
- With a single host the behaviour is unchanged (no prefix, stdin forwarded).

## Configuration

fgss reads an optional config file. It only changes **behaviour**: all paths
are fixed and cannot be configured (plugins in `/etc/fgss/scripts`, logs in
`/var/log/fgss/<user>/`, hosts from `~/.ssh/config`). Files, later ones
override earlier ones:

1. built-in defaults
2. `/etc/fgss/fgss.conf` (system-wide; installed by `make install` as a
   documented example, every option commented out at its default)
3. `~/.config/fgss/fgss.conf` (per user, `$XDG_CONFIG_HOME` is honoured)
4. command-line options

Syntax: `key = value`, one per line; `#` starts a comment (at the start of a
line or after a space); quotes around a value are optional; booleans are
`true/false`, `yes/no`, `on/off`, `1/0`. A missing file is fine, and a line
fgss cannot understand is reported as a warning and skipped.

| Option             | Default | Description |
| ------------------ | ------- | ----------- |
| `verbose`          | `false` | Same as `--verbose` (the flag can only turn it on). |
| `log_level`        | `info`  | Level written to `all.log`: `debug`, `info`, `warn`, `error`. |
| `ssh_options`      | empty   | Extra `ssh` arguments, whitespace-separated, e.g. `-o ConnectTimeout=10`. No shell, so no quoting. |
| `scp_options`      | empty   | Extra `scp` arguments (the upload). Same rules. |
| `remote_tmp_dir`   | `/tmp`  | Remote upload directory (absolute; letters, digits and `/ . _ -`). Use it when `/tmp` is `noexec`. |
| `keep_remote_file` | `false` | Do not remove the uploaded file afterwards (debugging). |
| `host_matching`    | `true`  | Let `run` expand a part of a host name; `false` uses the host exactly as typed. |

```sh
fgss config              # settings in effect and the files they came from
fgss config --example    # print the documented example file
```

## Tab completion

```sh
fgss completion fish | source          # this session (bash: eval "$(...)")
sudo make install                      # or install it for every shell
```

`make install` puts the scripts where the shells load them on their own
(`bash-completion/completions`, `zsh/site-functions`,
`fish/vendor_completions.d`); `install.sh` in fgss-scripts installs the fish
one for a single user.

- `fgss run <part><Tab>` completes **hosts** by substring and shows
  `user@address` next to each one, so `fgss run ait<Tab>` finds
  `ait-backup-win`. fish and zsh show a menu; bash lists them (set
  `show-all-if-ambiguous on` in `~/.inputrc` for the first Tab).
- The next word completes **plugins** and runnable files (executable or
  `*.sh`) in the current directory. Typing a path (`./x`, `scripts/x`)
  switches to ordinary file completion.

## Plugins

Plugins are scripts or binaries stored in the plugin directory, runnable by
name. Resolution order: an existing file at the given path, then
`<dir>/<name>`, then `<dir>/<name>.sh`.

- Default directory: `/etc/fgss/scripts`
- Override with `FGSS_SCRIPTS_DIR` (handy for development).
- `fgss plugins` lists the installed ones.

Bundled plugins ([scripts/](scripts/)):

- `health` – read-only host snapshot (load, memory, disk, top processes,
  failed units, listening ports, failed SSH logins, pending updates).

## Logging

Diagnostics go to files, not the terminal, so user-facing messages stay
short. Per-user logs are written to `/var/log/fgss/<user>/`:

- `all.log` – everything
- `error.log` – errors only

Everything that happens on a host is also written to the same two files in
`/var/log/fgss/<user>/<host>/`.

`--verbose` (or `verbose = true` in the [config](#configuration)) also
enables debug-level records and echoes them to the terminal; `log_level`
sets the level written to `all.log`. If the log directory is unusable, fgss warns once and carries on
without logging.

## Building and installing

Requires Go and an OpenSSH client.

```sh
make run ARGS="version"      # build and run using ./scripts as the plugin dir
sudo make install            # binary, plugins, example config, completions, log dir
```

`make install` honours `DESTDIR`, `PREFIX` (default `/usr`), `SYSCONFDIR`
and `LOGDIR`. Packaging files are provided for Arch ([PKGBUILD](PKGBUILD))
and Debian ([debian/](debian/)).

`dev-scripts/echo-args.sh` prints each argument in brackets; use it to check
quoting between fgss, ssh and the remote shell:

```sh
FGSS_SCRIPTS_DIR=dev-scripts ./fgss run myserver echo-args "a b" '$HOME' "it's"
```

## Project layout

```
src/cmd/fgss/                 entry point
src/internal/cli/cli_logic/   top-level argument parsing and command dispatch
src/internal/cli/cmd/         one package per command (run, hosts, groups, generate, add, remove, plugins, config, completion)
src/internal/cli/out/         usage text, terminal detection, logging
src/internal/inventory/       ~/.ssh/config + hosts.inv parsing, groups, host search
src/internal/config/          config file parsing + documented example (fgss.conf)
src/internal/completion/      bash/zsh/fish completion scripts (embedded)
src/internal/plugin/          plugin directory lookup
src/internal/remote/          scp/ssh upload and execution
src/internal/version/         version string
```

## License

The fgss program is licensed under the Apache License 2.0, see [LICENSE](LICENSE).

The bundled plugins in [scripts/](scripts/) (and `dev-scripts/`) are licensed under
the GNU General Public License v3.0 or later, see [scripts/LICENSE](scripts/LICENSE).
They run on the remote host as separate programs and are not linked with fgss. Scripts
you write yourself and run with fgss are not affected by either license.
