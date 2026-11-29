// SPDX-License-Identifier: Apache-2.0

// Package remote copies a file to a host and executes it there, using the
// system ssh and scp so ~/.ssh/config is honoured.
package remote

import (
	"crypto/rand"
	"encoding/hex"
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

func (r *Runner) run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = r.Stdin
	cmd.Stdout = r.Stdout
	cmd.Stderr = r.Stderr
	return cmd.Run()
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

	// 1. Upload
	if err := r.run(r.SCP, "-q", j.File, j.Target+":"+remote); err != nil {
		return fmt.Errorf("scp: %w", err)
	}

	// 2. Execute, then clean up
	p := shellQuote(remote)
	cmd := p
	for _, a := range j.Args {
		cmd += " " + shellQuote(a)
	}
	remoteCmd := fmt.Sprintf("chmod +x %s && %s; rc=$?; rm -f %s; exit $rc", p, cmd, p)
	if err := r.run(r.SSH, j.Target, remoteCmd); err != nil {
		return fmt.Errorf("ssh: %w", err)
	}
	return nil
}
