//go:build linux || darwin

package cmd

import (
	"testing"
	"time"

	"github.com/creack/pty"
	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

func TestFlushTerminalInput_discards_queued_input(t *testing.T) {
	// arrange
	ptmx, tty, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer ptmx.Close()
	defer tty.Close()
	fd := int(tty.Fd())
	if _, err := term.MakeRaw(fd); err != nil {
		t.Fatal(err)
	}
	if _, err := ptmx.Write([]byte("abc\ndef")); err != nil {
		t.Fatal(err)
	}
	fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	if n, err := unix.Poll(fds, int(2*time.Second/time.Millisecond)); err != nil || n != 1 {
		t.Fatalf("input never became readable: n=%d err=%v", n, err)
	}

	// act
	if err := flushTerminalInput(fd); err != nil {
		t.Fatalf("flush: %v", err)
	}

	// assert
	if err := unix.SetNonblock(fd, true); err != nil {
		t.Fatal(err)
	}
	n, err := unix.Read(fd, make([]byte, 64))
	if n > 0 {
		t.Errorf("%d bytes survived the flush", n)
	}
	if err != unix.EAGAIN {
		t.Errorf("expected EAGAIN on an empty queue, got %v", err)
	}
}
