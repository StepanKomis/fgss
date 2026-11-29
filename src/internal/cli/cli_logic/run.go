// SPDX-License-Identifier: Apache-2.0

package cli_logic

import (
	"errors"
	"io"

	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
	"github.com/StepanKomis/fgss/src/internal/remote"
)

// Parse splits the arguments that follow "run":
//
//	[run-options] <host> <script> [script-args...]
//
// Parsing stops at <host>, so everything after <script> belongs to the
// script and is returned verbatim in Job.Args.
func Parse(args []string, stderr io.Writer) (remote.Job, error) {
	fs := cli_out.NewFlagSet("run", stderr)
	if err := fs.Parse(args); err != nil {
		return remote.Job{}, err
	}
	rest := fs.Args()
	if len(rest) < 2 {
		return remote.Job{}, errors.New("run needs <host> and <script>")
	}
	job := remote.Job{Target: rest[0], File: rest[1]}
	if len(rest) > 2 {
		job.Args = rest[2:]
	}
	return job, nil
}
