// SPDX-License-Identifier: Apache-2.0

package completion

import (
	"fmt"
	"github.com/StepanKomis/fgss/src/internal/cli/exit"
	"io"
	"log/slog"
	"strings"

	appcompletion "github.com/StepanKomis/fgss/src/internal/completion"
)

// Run handles `fgss completion <bash|zsh|fish>`.
func Run(args []string, stdout, stderr io.Writer, log *slog.Logger) int {
	if len(args) != 1 {
		fmt.Fprintf(stderr, "fgss: completion needs a shell: %s\n", strings.Join(appcompletion.Shells, ", "))
		return exit.Usage
	}
	if err := appcompletion.Write(stdout, args[0]); err != nil {
		log.Error("completion", "err", err)
		fmt.Fprintln(stderr, "fgss:", err)
		return exit.Usage
	}
	return exit.OK
}
