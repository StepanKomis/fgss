// SPDX-License-Identifier: Apache-2.0

// Package completion generates shell completion scripts for fgss.
//
// Host completion calls `fgss hosts --names <typed>`, which does a substring
// search of ~/.ssh/config. The scripts must not filter those candidates by
// prefix again, otherwise typing "prod" could never complete "web-prod".
package completion

import (
	"embed"
	"fmt"
	"io"
)

// Shells lists the supported shell names.
var Shells = []string{"bash", "zsh", "fish"}

//go:embed all:scripts
var scripts embed.FS

// scriptFile maps a shell to its script in scripts/.
var scriptFile = map[string]string{
	"bash": "scripts/fgss.bash",
	"zsh":  "scripts/_fgss",
	"fish": "scripts/fgss.fish",
}

// Write writes the completion script for shell to w.
func Write(w io.Writer, shell string) error {
	name, ok := scriptFile[shell]
	if !ok {
		return fmt.Errorf("unsupported shell %q (use bash, zsh or fish)", shell)
	}
	b, err := scripts.ReadFile(name)
	if err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}
