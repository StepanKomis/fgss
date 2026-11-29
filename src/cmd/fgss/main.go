// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"

	"github.com/StepanKomis/fgss/src/internal/cli/cli_logic"
)

func main() {
	os.Exit(cli_logic.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
