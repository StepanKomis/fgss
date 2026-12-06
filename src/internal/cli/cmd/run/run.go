// SPDX-License-Identifier: Apache-2.0

package run

import (
	"errors"
	"io"
	"strings"

	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
	"github.com/StepanKomis/fgss/src/internal/inventory"
	"github.com/StepanKomis/fgss/src/internal/remote"
)

// RunSpec is a parsed `fgss run` command line: one script, one or more hosts.
type RunSpec struct {
	Targets  []string // host arguments as typed, split on commas
	File     string   // script to upload
	Args     []string // script arguments, verbatim
	Parallel int      // hosts running at once; 1 means one after another
	FailFast bool     // stop starting new hosts after the first failure

	// Conns maps a host name to how ssh reaches it (hosts.inv hosts only);
	// set by Run after the targets are resolved.
	Conns map[string]inventory.Conn
}

// Job returns the job for one host of the spec.
func (s RunSpec) Job(target string) remote.Job {
	j := remote.Job{Target: target, File: s.File, Args: s.Args}
	if c, ok := s.Conns[target]; ok {
		j.Target, j.Opts = c.Dest, c.Opts
	}
	return j
}

// Parse splits the arguments that follow "run":
//
//	[run-options] <host>[,<host>...] <script> [script-args...]
//
// Parsing stops at the host list, so everything after <script> belongs to
// the script and is returned verbatim in RunSpec.Args.
func Parse(args []string, stderr io.Writer) (RunSpec, error) {
	fs := cli_out.NewFlagSet("run", stderr)
	spec := RunSpec{Parallel: 1}
	fs.IntVar(&spec.Parallel, "j", 1, "hosts to run at once")
	fs.IntVar(&spec.Parallel, "parallel", 1, "hosts to run at once")
	fs.BoolVar(&spec.FailFast, "fail-fast", false, "stop starting new hosts after the first failure")
	if err := fs.Parse(args); err != nil {
		return RunSpec{}, err
	}
	if spec.Parallel < 1 {
		return RunSpec{}, errors.New("-j must be at least 1")
	}
	rest := fs.Args()
	if len(rest) < 2 {
		return RunSpec{}, errors.New("run needs <host> and <script>")
	}
	spec.Targets = splitHosts(rest[0])
	if len(spec.Targets) == 0 {
		return RunSpec{}, errors.New("run needs at least one host")
	}
	spec.File = rest[1]
	if len(rest) > 2 {
		spec.Args = rest[2:]
	}
	return spec, nil
}

// splitHosts splits a comma-separated host list, dropping empty entries.
func splitHosts(s string) []string {
	var out []string
	for _, h := range strings.Split(s, ",") {
		if h = strings.TrimSpace(h); h != "" {
			out = append(out, h)
		}
	}
	return out
}
