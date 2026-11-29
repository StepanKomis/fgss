// SPDX-License-Identifier: Apache-2.0

package completion

import (
	"bytes"
	"strings"
	"testing"
)

func TestWrite(t *testing.T) {
	for _, sh := range Shells {
		var b bytes.Buffer
		if err := Write(&b, sh); err != nil {
			t.Fatalf("%s: %v", sh, err)
		}
		if !strings.Contains(b.String(), "fgss hosts --") {
			t.Errorf("%s script does not call fgss hosts --", sh)
		}
	}
	if err := Write(&bytes.Buffer{}, "tcsh"); err == nil {
		t.Error("unsupported shell accepted")
	}
}
