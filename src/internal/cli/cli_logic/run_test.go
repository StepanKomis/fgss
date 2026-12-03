// SPDX-License-Identifier: Apache-2.0

package cli_logic

import (
	"errors"
	"flag"
	"io"
	"reflect"
	"testing"

	"github.com/StepanKomis/fgss/src/internal/remote"
)

func TestParseRun(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want remote.Job
	}{
		{"host and script", []string{"alice@srv", "health"},
			remote.Job{Target: "alice@srv", File: "health"}},
		{"script args verbatim", []string{"srv", "health", "-x", "--all", "a b"},
			remote.Job{Target: "srv", File: "health", Args: []string{"-x", "--all", "a b"}}},
		{"double dash belongs to the script", []string{"srv", "health", "--", "-x"},
			remote.Job{Target: "srv", File: "health", Args: []string{"--", "-x"}}},
		{"flag-like script arg that looks like run option", []string{"srv", "health", "-h"},
			remote.Job{Target: "srv", File: "health", Args: []string{"-h"}}},
		{"empty arg kept", []string{"srv", "health", ""},
			remote.Job{Target: "srv", File: "health", Args: []string{""}}},
	}
	for _, c := range cases {
		got, err := Parse(c.args, io.Discard)
		if err != nil {
			t.Errorf("%s: unexpected error %v", c.name, err)
			continue
		}
		if len(got.Targets) != 1 || !reflect.DeepEqual(got.Job(got.Targets[0]), c.want) {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestParseMultiHost(t *testing.T) {
	got, err := Parse([]string{"-j", "3", "--fail-fast", "a, b,,c@x", "health", "-j", "9"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	want := RunSpec{Targets: []string{"a", "b", "c@x"}, File: "health", Args: []string{"-j", "9"}, Parallel: 3, FailFast: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	for _, args := range [][]string{{",", "s"}, {"-j", "0", "a,b", "s"}} {
		if _, err := Parse(args, io.Discard); err == nil {
			t.Errorf("Parse(%q) should fail", args)
		}
	}
}

func TestParseRunErrors(t *testing.T) {
	for _, args := range [][]string{nil, {"srv"}} {
		if _, err := Parse(args, io.Discard); err == nil {
			t.Errorf("Parse(%q) should fail", args)
		}
	}
	if _, err := Parse([]string{"-nope", "srv", "s"}, io.Discard); err == nil {
		t.Error("unknown run option should fail")
	}
	if _, err := Parse([]string{"-h"}, io.Discard); !errors.Is(err, flag.ErrHelp) {
		t.Errorf("-h should return flag.ErrHelp, got %v", err)
	}
}
