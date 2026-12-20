//go:build e2e

// Package testutil provides shared helpers for e2e tests.
package testutil

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/creack/pty"
	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

// ProjectRoot returns the absolute path to the repository root.
func ProjectRoot() string {
	_, file, _, _ := runtime.Caller(0)
	// file is .../test/e2e/testutil/testutil.go — go up 3 levels
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

// FixtureDir returns the absolute path to test/e2e/<cmd>/fixtures/<name>.
func FixtureDir(cmd, name string) string {
	return filepath.Join(ProjectRoot(), "test", "e2e", cmd, "fixtures", name)
}

// Run executes the ward binary with the given working directory and args.
// Returns stdout, stderr, and exit code.
// The child environment defaults to WARD_AI_MODE=0 so tests simulate a human
// caller even when the suite itself runs under an agent — unless the test sets
// WARD_AI_MODE explicitly (which the AI-mode tests do).
func Run(t *testing.T, bin, dir string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var outBuf, errBuf bytes.Buffer
	c := exec.Command(bin, args...)
	c.Dir = dir
	c.Stdout = &outBuf
	c.Stderr = &errBuf
	c.Env = childEnv()
	err := c.Run()
	stdout = outBuf.String()
	stderr = errBuf.String()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = 1
		}
	}
	return
}

// childEnv builds the environment for a ward child process. Ward detects AI mode
// from its parent process chain, so a suite running under an agent would trip
// auto-detection; WARD_AI_MODE=0 is injected unless the test already set it.
func childEnv() []string {
	env := os.Environ()
	for _, e := range env {
		if k, _, _ := strings.Cut(e, "="); k == "WARD_AI_MODE" {
			return env
		}
	}
	return append(env, "WARD_AI_MODE=0")
}

// BuildBin builds the ward binary and returns its path.
// The binary is written to a temp file; the caller must remove it when done.
func BuildBin() (string, error) {
	bin, err := os.CreateTemp("", "ward-e2e-*")
	if err != nil {
		return "", err
	}
	bin.Close()
	path := bin.Name()
	cmd := exec.Command("go", "build", "-o", path, "./cmd/ward")
	cmd.Dir = ProjectRoot()
	if out, err := cmd.CombinedOutput(); err != nil {
		os.Remove(path)
		return "", fmt.Errorf("build ward: %w\n%s", err, out)
	}
	return path, nil
}

// Contains reports whether substr is in s.
func Contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

// RunWithStdin executes the ward binary with stdin piped from input.
// Returns the exit code.
func RunWithStdin(t *testing.T, bin, dir, input string, args ...string) int {
	t.Helper()
	c := exec.Command(bin, args...)
	c.Dir = dir
	c.Stdin = strings.NewReader(input)
	c.Stdout = nil
	c.Stderr = nil
	c.Env = childEnv()
	err := c.Run()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode()
		}
		return 1
	}
	return 0
}

// RunWithStdinFull executes the ward binary with stdin piped from input,
// capturing stdout, stderr and the exit code.
func RunWithStdinFull(t *testing.T, bin, dir, input string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var outBuf, errBuf bytes.Buffer
	c := exec.Command(bin, args...)
	c.Dir = dir
	c.Stdin = strings.NewReader(input)
	c.Stdout = &outBuf
	c.Stderr = &errBuf
	c.Env = childEnv()
	err := c.Run()
	stdout = outBuf.String()
	stderr = errBuf.String()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = 1
		}
	}
	return
}

// RunCmd runs an arbitrary OS command and returns exit code.
func RunCmd(t *testing.T, name string, args ...string) int {
	t.Helper()
	c := exec.Command(name, args...)
	c.Env = childEnv()
	err := c.Run()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode()
		}
		return 1
	}
	return 0
}

// StripANSI removes ANSI escape codes from s.
func StripANSI(s string) string {
	var out strings.Builder
	inEsc := false
	for i := 0; i < len(s); i++ {
		if s[i] == '\033' {
			inEsc = true
			continue
		}
		if inEsc {
			if s[i] == 'm' {
				inEsc = false
			}
			continue
		}
		out.WriteByte(s[i])
	}
	return out.String()
}

const (
	PromptMarker  = "(0 chars)"
	ptyWaitPrompt = 10 * time.Second
	ptyWaitExit   = 20 * time.Second
	ptyPoll       = 5 * time.Millisecond
)

// RunWithPTY executes the ward binary with stdin, stdout and stderr attached to
// a real pseudo-terminal. When input is non-nil it is written in one go only
// after the prompt marker "(0 chars)" shows up in the output (bounded wait); a
// run that never prompts simply gets no input. output is the raw terminal
// stream (stdout and stderr merged, escape sequences included). stateEqual
// reports whether the terminal attributes after the process exited equal those
// before it started.
func RunWithPTY(t *testing.T, bin, dir string, input []byte, args ...string) (output string, code int, stateEqual bool) {
	t.Helper()
	output, code, stateEqual, _ = RunWithPTYLeftover(t, bin, dir, input, args...)
	return output, code, stateEqual
}

// RunWithPTYLeftover behaves like RunWithPTY and also returns the bytes still
// sitting unread in the terminal input queue after the process exited. The
// parent keeps the slave side open, so anything the process left behind (what
// would leak to the shell on a real terminal) is still there to be read.
func RunWithPTYLeftover(t *testing.T, bin, dir string, input []byte, args ...string) (output string, code int, stateEqual bool, leftover []byte) {
	t.Helper()
	ptmx, tty, err := pty.Open()
	if err != nil {
		t.Fatalf("pty open: %v", err)
	}
	defer ptmx.Close()
	defer tty.Close()

	before, err := term.GetState(int(tty.Fd()))
	if err != nil {
		t.Fatalf("terminal state before: %v", err)
	}

	c := exec.Command(bin, args...)
	c.Dir = dir
	c.Stdin = tty
	c.Stdout = tty
	c.Stderr = tty
	c.Env = childEnv()
	if err := c.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}

	var mu sync.Mutex
	var buf bytes.Buffer
	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		chunk := make([]byte, 4096)
		for {
			n, err := ptmx.Read(chunk)
			if n > 0 {
				mu.Lock()
				buf.Write(chunk[:n])
				mu.Unlock()
			}
			if err != nil {
				return
			}
		}
	}()
	seen := func() string {
		mu.Lock()
		defer mu.Unlock()
		return buf.String()
	}

	waitDone := make(chan error, 1)
	go func() { waitDone <- c.Wait() }()

	var waitErr error
	exited := false
	if input != nil {
		deadline := time.After(ptyWaitPrompt)
		tick := time.NewTicker(ptyPoll)
	prompt:
		for {
			select {
			case waitErr = <-waitDone:
				exited = true
				break prompt
			case <-deadline:
				break prompt
			case <-tick.C:
				if strings.Contains(seen(), PromptMarker) {
					go func() { _, _ = ptmx.Write(input) }()
					break prompt
				}
			}
		}
		tick.Stop()
	}
	if !exited {
		select {
		case waitErr = <-waitDone:
		case <-time.After(ptyWaitExit):
			_ = c.Process.Kill()
			waitErr = <-waitDone
			t.Errorf("ward %v did not exit; output so far: %q", args, seen())
		}
	}

	after, err := term.GetState(int(tty.Fd()))
	if err != nil {
		t.Fatalf("terminal state after: %v", err)
	}
	stateEqual = reflect.DeepEqual(before, after)
	leftover = drainInputQueue(int(tty.Fd()))

	tty.Close()
	select {
	case <-readDone:
	case <-time.After(2 * time.Second):
		ptmx.Close()
		<-readDone
	}

	if waitErr != nil {
		if ee, ok := waitErr.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = 1
		}
	}
	return seen(), code, stateEqual, leftover
}

func drainInputQueue(fd int) []byte {
	if _, err := term.MakeRaw(fd); err != nil {
		return nil
	}
	if err := unix.SetNonblock(fd, true); err != nil {
		return nil
	}
	var got []byte
	chunk := make([]byte, 4096)
	for {
		n, err := unix.Read(fd, chunk)
		if n <= 0 || err != nil {
			return got
		}
		got = append(got, chunk[:n]...)
	}
}
