// SPDX-License-Identifier: Apache-2.0

package run

import (
	"bytes"
	"fmt"
	"github.com/StepanKomis/fgss/src/internal/cli/exit"
	cli_out "github.com/StepanKomis/fgss/src/internal/cli/out"
	"github.com/StepanKomis/fgss/src/internal/cli/out/logging"
	"io"
	"log/slog"
	"math/rand/v2"
	"sync"

	"github.com/StepanKomis/fgss/src/internal/config"
	"github.com/StepanKomis/fgss/src/internal/remote"
)

// result is the outcome of one host.
type result struct {
	target  string
	err     error
	skipped bool // not started because of --fail-fast
}

// runHosts runs the job on every target and returns the exit code: 0 when all
// succeeded, 1 otherwise. A single target behaves exactly like before (no
// prefix, stdin forwarded). With several, each output line is prefixed with
// the host and stdin is not forwarded, since it cannot be shared.
func runHosts(spec RunSpec, targets []string, cfg config.Config, stdout, stderr io.Writer, log *slog.Logger) int {
	if len(targets) == 1 {
		hlog, closeHost := hostLog(log, targets[0], stderr)
		defer closeHost()
		if err := remote.New(stdout, stderr, hlog).WithConfig(cfg).Run(spec.Job(targets[0])); err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return exit.Error
		}
		return exit.OK
	}

	var mu sync.Mutex // keeps whole lines from different hosts apart
	results := make([]result, len(targets))
	sem := make(chan struct{}, spec.Parallel)
	var wg sync.WaitGroup
	var failed bool // guarded by mu

	for i, t := range targets {
		sem <- struct{}{} // waits for a free slot, so --fail-fast sees earlier failures
		mu.Lock()
		stop := spec.FailFast && failed
		mu.Unlock()
		if stop {
			<-sem
			results[i] = result{target: t, skipped: true}
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			p := colorPrefix(t, stdout)
			out := newPrefixWriter(stdout, p, &mu)
			errw := newPrefixWriter(stderr, p, &mu)
			hlog, closeHost := hostLog(log, t, stderr)
			defer closeHost()
			r := remote.New(out, errw, hlog).WithConfig(cfg)
			r.Stdin = nil
			err := r.Run(spec.Job(t))
			out.Flush()
			errw.Flush()
			if err != nil {
				mu.Lock()
				failed = true
				fmt.Fprintf(stderr, "%serror: %v\n", p, err)
				mu.Unlock()
			}
			results[i] = result{target: t, err: err}
		}()
	}
	wg.Wait()
	return summarize(results, stderr, log)
}

// hostLog returns log extended with the host's own log files. If they cannot
// be opened it warns once on stderr and returns log unchanged.
func hostLog(log *slog.Logger, host string, stderr io.Writer) (*slog.Logger, func()) {
	hlog, closeHost, err := logging.ForHost(log, host)
	if err != nil {
		log.Warn("host log", "host", host, "err", err)
		fmt.Fprintf(stderr, "fgss: warning: no log for %s: %v\n", host, err)
	}
	return hlog, closeHost
}

// summarize prints one line with the totals plus one per failed or skipped
// host, and returns the exit code.
func summarize(results []result, stderr io.Writer, log *slog.Logger) int {
	var ok, bad, skipped int
	for _, r := range results {
		switch {
		case r.skipped:
			skipped++
		case r.err != nil:
			bad++
		default:
			ok++
		}
	}
	line := fmt.Sprintf("fgss: %d hosts: %d ok, %d failed", len(results), ok, bad)
	if skipped > 0 {
		line += fmt.Sprintf(", %d skipped", skipped)
	}
	fmt.Fprintln(stderr, line)
	for _, r := range results {
		switch {
		case r.skipped:
			fmt.Fprintf(stderr, "  %s: skipped\n", r.target)
		case r.err != nil:
			fmt.Fprintf(stderr, "  %s: %v\n", r.target, r.err)
		}
	}
	log.Info("run summary", "ok", ok, "failed", bad, "skipped", skipped)
	if bad+skipped > 0 {
		return exit.Error
	}
	return exit.OK
}

// palette is the set of ANSI foreground colors a host prefix can get. Red is
// left out so it stays recognisable as an error color.
var palette = []int{32, 33, 34, 35, 36, 92, 93, 94, 95, 96}

// colorPrefix returns "[host] ", wrapped in a randomly chosen color when w is
// a terminal and NO_COLOR is not set.
func colorPrefix(host string, w io.Writer) string {
	plain := "[" + host + "] "
	if !cli_out.IsTerminal(w) {
		return plain
	}
	return fmt.Sprintf("\x1b[%dm[%s]\x1b[0m ", palette[rand.IntN(len(palette))], host)
}

// prefixWriter writes every complete line to w with prefix in front. Writes
// to w are serialised by mu, which is shared between all hosts.
type prefixWriter struct {
	w      io.Writer
	prefix string
	mu     *sync.Mutex
	buf    []byte
}

func newPrefixWriter(w io.Writer, prefix string, mu *sync.Mutex) *prefixWriter {
	return &prefixWriter{w: w, prefix: prefix, mu: mu}
}

func (p *prefixWriter) Write(b []byte) (int, error) {
	p.buf = append(p.buf, b...)
	for {
		i := bytes.IndexByte(p.buf, '\n')
		if i < 0 {
			return len(b), nil
		}
		p.emit(p.buf[:i+1])
		p.buf = p.buf[i+1:]
	}
}

// Flush writes a trailing line that had no newline.
func (p *prefixWriter) Flush() {
	if len(p.buf) > 0 {
		p.emit(append(p.buf, '\n'))
		p.buf = nil
	}
}

func (p *prefixWriter) emit(line []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	io.WriteString(p.w, p.prefix+string(line))
}
