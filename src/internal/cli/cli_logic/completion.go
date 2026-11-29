// SPDX-License-Identifier: Apache-2.0

package cli_logic

import (
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/StepanKomis/fgss/src/internal/completion"
)

// completionCmd handles `fgss completion <bash|zsh|fish>`.
func completionCmd(args []string, stdout, stderr io.Writer, log *slog.Logger) int {
	if len(args) != 1 {
		fmt.Fprintf(stderr, "fgss: completion needs a shell: %s\n", strings.Join(completion.Shells, ", "))
		return exitUsage
	}
	if err := completion.Write(stdout, args[0]); err != nil {
		log.Error("completion", "err", err)
		fmt.Fprintln(stderr, "fgss:", err)
		return exitUsage
	}
	return exitOK
}
