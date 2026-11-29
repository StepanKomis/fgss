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
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Job describes one file to run on one host.
type Job struct {
	Target string   // "user@host" or an alias from ~/.ssh/config
	File   string   // local script or binary to upload
	Args   []string // arguments for the script, passed through verbatim
}

// Runner runs files on remote hosts. The zero value is not usable; use New.
type Runner struct {
	SCP, SSH string // executables, looked up on PATH
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
}

// New returns a Runner wired to the process's standard streams, so ssh
// prompts (passphrase, host key confirmation) and remote output are visible.
func New() *Runner {
	return &Runner{SCP: "scp", SSH: "ssh", Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr}
}

func (r *Runner) run(stderr io.Writer, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = r.Stdin
	cmd.Stdout = r.Stdout
	cmd.Stderr = stderr
	return cmd.Run()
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
func remotePath(file string) (string, error) {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	name := unsafeName.ReplaceAllString(filepath.Base(file), "_")
	return "/tmp/fgss-" + hex.EncodeToString(b[:]) + "-" + name, nil
}

// Run copies j.File to the remote host, executes it with j.Args, then
// removes it.
func (r *Runner) Run(j Job) error {
	remote, err := remotePath(j.File)
	if err != nil {
		return err
	}

	// 1. Upload. scp's own diagnostics are discarded; the user gets a
	// short message instead.
	if err := r.run(io.Discard, r.SCP, "-q", j.File, j.Target+":"+remote); err != nil {
		if exitCode(err) == sshConnFailed {
			return errors.New("could not connect to the server")
		}
		return errors.New("upload failed")
	}

	// 2. Execute, then clean up
	p := shellQuote(remote)
	cmd := p
	for _, a := range j.Args {
		cmd += " " + shellQuote(a)
	}
	remoteCmd := fmt.Sprintf("chmod +x %s && %s; rc=$?; rm -f %s; exit $rc", p, cmd, p)
	// -q silences ssh's own messages; stderr is still passed through because
	// it carries the script's own error output.
	if err := r.run(r.Stderr, r.SSH, "-q", j.Target, remoteCmd); err != nil {
		switch code := exitCode(err); code {
		case sshConnFailed:
			return errors.New("connection to the server was lost during script execution")
		case -1:
			return errors.New("script execution failed")
		default:
			return fmt.Errorf("script exited with status %d", code)
		}
	}
	return nil
}
