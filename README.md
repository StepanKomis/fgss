# FGSS

**F**ucking **G**ood **S**ecure **S**hell

Push a local script (or binary) to a remote host over `ssh`/`scp`, run it
there, and clean up afterwards. It uses the system `ssh` and `scp`, so your
`~/.ssh/config` (aliases, keys, jump hosts) just works.

## Usage

```
fgss [options] run [run-options] <host> <script|path> [script-args...]
fgss version
```

- `<host>` – `user@host` or an alias from `~/.ssh/config`.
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

## Plugins

Plugins are scripts or binaries stored in the plugin directory, runnable by
name. Resolution order: an existing file at the given path, then
`<dir>/<name>`, then `<dir>/<name>.sh`.

- Default directory: `/etc/fgss/scripts`
- Override with `FGSS_SCRIPTS_DIR` (handy for development).

Bundled plugins ([scripts/](scripts/)):

- `health` – read-only host snapshot (load, memory, disk, top processes,
  failed units, listening ports, failed SSH logins, pending updates).

## Logging

Diagnostics go to files, not the terminal, so user-facing messages stay
short. Per-user logs are written to `/var/log/fgss/<user>/`:

- `all.log` – everything
- `error.log` – errors only

`--verbose` also enables debug-level records and echoes them to the
terminal. If the log directory is unusable, fgss warns once and carries on
without logging.

## Building and installing

Requires Go and an OpenSSH client.

```sh
make run ARGS="version"      # build and run using ./scripts as the plugin dir
sudo make install            # binary, plugins and log dir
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
src/internal/cli/cli_logic/   argument parsing and command dispatch
src/internal/cli/out/         usage text, logging
src/internal/plugin/          plugin directory lookup
src/internal/remote/          scp/ssh upload and execution
src/internal/version/         version string
```

## License

Apache License 2.0, see [LICENSE](LICENSE).
