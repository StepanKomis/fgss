// SPDX-License-Identifier: Apache-2.0

// Package remote copies a file to a host and executes it there, using the
// system ssh and scp so ~/.ssh/config is honoured.
package remote

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/StepanKomis/fgss/src/internal/cli/out/logging"
	"github.com/StepanKomis/fgss/src/internal/config"
)

// Job describes one file to run on one host.
type Job struct {
	Target string   // "user@host" or an alias from ~/.ssh/config
	File   string   // local script or binary to upload
	Args   []string // arguments for the script, passed through verbatim
	Opts   []string // per-host ssh/scp options (port, jump, key), after the global ones
}

// Runner runs files on remote hosts. The zero value is not usable; use New.
type Runner struct {
	SCP, SSH string // executables, looked up on PATH
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
	Log      *slog.Logger // nil discards

	SSHOpts, SCPOpts []string // extra arguments for ssh / scp, in front of the host
	TmpDir           string   // remote upload directory; empty means /tmp
	Keep             bool     // leave the uploaded file on the host
}

func (r *Runner) log() *slog.Logger {
	if r.Log == nil {
		return slog.New(slog.DiscardHandler)
	}
	return r.Log
}

// New returns a Runner that reads from the process's stdin and writes remote
// output to stdout and stderr, so ssh prompts (passphrase, host key
// confirmation) and remote output are visible.
func New(stdout, stderr io.Writer, log *slog.Logger) *Runner {
	return &Runner{SCP: "scp", SSH: "ssh", Stdin: os.Stdin, Stdout: stdout, Stderr: stderr, Log: log}
}

// WithConfig applies the remote-related settings of cfg and returns r.
func (r *Runner) WithConfig(cfg config.Config) *Runner {
	r.SSHOpts, r.SCPOpts = cfg.SSHOptions, cfg.SCPOptions
	r.TmpDir, r.Keep = cfg.RemoteTmpDir, cfg.KeepRemoteFile
	return r
}

// run executes name, sending its stderr to stderr (nil keeps it out of the
// terminal) and also to the log.
func (r *Runner) run(stderr io.Writer, name string, args ...string) error {
	out := logging.NewLineWriter(r.log(), slog.LevelInfo, "tool", name, "stream", "stdout")
	errw := logging.NewLineWriter(r.log(), slog.LevelInfo, "tool", name, "stream", "stderr")
	defer out.Flush()
	defer errw.Flush()

	cmd := exec.Command(name, args...)
	cmd.Stdin = r.Stdin
	cmd.Stdout = io.MultiWriter(r.Stdout, out)
	if stderr == nil {
		stderr = io.Discard
		errw.Msg = "hidden output" // not on the terminal, so verbose shows it
	}
	cmd.Stderr = io.MultiWriter(stderr, errw)
	r.log().Info("exec", "tool", name, "args", args)
	err := cmd.Run()
	if err != nil {
		r.log().Error("exec failed", "tool", name, "exit", exitCode(err), "err", err)
	} else {
		r.log().Info("exec done", "tool", name)
	}
	return err
}

// sshConnFailed is the exit status ssh and scp use for their own failures
// (cannot connect, connection dropped, auth failed), as opposed to the status
// of the remote command.
const sshConnFailed = 255

func exitCode(err error) int {
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return -1
}

// shellQuote wraps s in single quotes for a POSIX shell. ssh joins its
// arguments and the remote shell parses them again, so anything that reaches
// the remote command line has to be quoted.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// remotePath returns an unpredictable path for the uploaded file, so another
// user on the host cannot pre-create it (or a symlink) at a known location.
func remotePath(dir, file string) (string, error) {
	if dir == "" {
		dir = "/tmp"
	}
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	name := unsafeName.ReplaceAllString(filepath.Base(file), "_")
	return strings.TrimRight(dir, "/") + "/fgss-" + hex.EncodeToString(b[:]) + "-" + name, nil
}

// Run copies j.File to the remote host, executes it with j.Args, then
// removes it.
func (r *Runner) Run(j Job) error {
	r.log().Info("run", "target", j.Target, "file", j.File, "args", j.Args)
	remote, err := remotePath(r.TmpDir, j.File)
	if err != nil {
		r.log().Error("remote path", "err", err)
		return err
	}

	r.log().Debug("remote path", "path", remote)

	// 1. Upload. scp's own diagnostics are discarded; the user gets a
	// short message instead.
	if err := r.run(nil, r.SCP, r.scpArgs(j.Opts, j.File, j.Target+":"+remote)...); err != nil {
		if exitCode(err) == sshConnFailed {
			return r.fail("could not connect to the server")
		}
		return r.fail("upload failed")
	}

	// 2. Execute, then clean up
	p := shellQuote(remote)
	cmd := p
	for _, a := range j.Args {
		cmd += " " + shellQuote(a)
	}
	remoteCmd := fmt.Sprintf("chmod +x %s && %s; rc=$?; rm -f %s; exit $rc", p, cmd, p)
	if r.Keep {
		r.log().Info("keeping remote file", "path", remote)
		remoteCmd = fmt.Sprintf("chmod +x %s && %s", p, cmd)
	}
	r.log().Debug("remote command", "cmd", remoteCmd)
	// -q silences ssh's own messages; stderr is still passed through because
	// it carries the script's own error output.
	if err := r.run(r.Stderr, r.SSH, r.sshArgs(j.Opts, j.Target, remoteCmd)...); err != nil {
		switch code := exitCode(err); code {
		case sshConnFailed:
			return r.fail("connection to the server was lost during script execution")
		case -1:
			return r.fail("script execution failed")
		default:
			return r.fail(fmt.Sprintf("script exited with status %d", code))
		}
	}
	r.log().Info("run done", "target", j.Target)
	return nil
}

// scpArgs puts the configured options in front of the file arguments.
func (r *Runner) scpArgs(opts []string, args ...string) []string {
	return append(append(append([]string{}, r.SCPOpts...), opts...), args...)
}

// sshArgs builds the ssh arguments: configured options, -q, host, command.
func (r *Runner) sshArgs(opts []string, target, cmd string) []string {
	return append(append(append(append([]string{}, r.SSHOpts...), opts...), "-q"), target, cmd)
}

// fail logs the user-facing message and returns it as an error.
func (r *Runner) fail(msg string) error {
	r.log().Error(msg)
	return errors.New(msg)
}
