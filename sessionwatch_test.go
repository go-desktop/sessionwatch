// Copyright (c) 2026, the go-desktop/sessionwatch authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause license that can be
// found in the LICENSE file.

package sessionwatch

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
)

func TestEventString(t *testing.T) {
	for ev, want := range map[Event]string{
		Lock: "lock", Unlock: "unlock", Sleep: "sleep", Resume: "resume",
		Shutdown: "shutdown", 0: "Event(0)", 99: "Event(99)",
	} {
		if got := ev.String(); got != want {
			t.Errorf("Event(%d).String() = %q, want %q", int(ev), got, want)
		}
	}
}

func TestEventGone(t *testing.T) {
	for ev, want := range map[Event]bool{
		Lock: true, Sleep: true, Shutdown: true, Unlock: false, Resume: false, 0: false,
	} {
		if got := ev.Gone(); got != want {
			t.Errorf("%v.Gone() = %v, want %v", ev, got, want)
		}
	}
}

func TestLogTo(t *testing.T) {
	old := Logf
	defer func() { Logf = old }()
	Logf("silent by default %d", 1) // must not panic
	var b bytes.Buffer
	LogTo(&b)
	Logf("mode %s", "x")
	if got := b.String(); got != "mode x\n" {
		t.Errorf("LogTo wrote %q", got)
	}
}

func toEvent(n int) (Event, bool) {
	if n == 0 {
		return 0, false
	}
	return Event(n), true
}

func TestForwardMapsDropsAndCloses(t *testing.T) {
	in := make(chan int)
	out := forward(context.Background(), in, toEvent)
	go func() {
		in <- 1
		in <- 0 // dropped
		in <- 3
		close(in)
	}()
	got := collect(t, out)
	if len(got) != 2 || got[0] != Lock || got[1] != Sleep {
		t.Errorf("got %v, want [lock sleep]", got)
	}
}

func TestForwardEndsWithContextWhileIdle(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	out := forward(ctx, make(chan int), toEvent) // the source never speaks
	cancel()
	waitClosed(t, out)
}

func TestForwardEndsWithContextWhileSending(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	in := make(chan int, 3)
	in <- 1
	in <- 2
	in <- 3
	out := forward(ctx, in, toEvent) // nobody reads out: the second send blocks
	time.Sleep(20 * time.Millisecond)
	cancel()
	collect(t, out) // drains what fits; the close proves the goroutine left
}

func TestUnsupported(t *testing.T) {
	src := errors.New("source: unsupported")
	err := unsupported(src, src)
	if !errors.Is(err, ErrUnsupported) {
		t.Errorf("%v does not wrap ErrUnsupported", err)
	}
	other := errors.New("bus unreachable")
	if got := unsupported(other, src); got != other || errors.Is(got, ErrUnsupported) {
		t.Errorf("an ordinary failure was rewritten: %v", got)
	}
}

// collect reads ch until it closes, failing (rather than hanging) when it does
// not within 5 s. Every per-OS test reads through it.
func collect(t *testing.T, ch <-chan Event) []Event {
	t.Helper()
	var got []Event
	deadline := time.After(5 * time.Second)
	for {
		select {
		case ev, ok := <-ch:
			if !ok {
				return got
			}
			got = append(got, ev)
			if len(got) > 100 {
				t.Fatal("more than 100 events: not a source that closes")
			}
		case <-deadline:
			t.Fatal("channel not closed")
		}
	}
}

func waitClosed(t *testing.T, ch <-chan Event) {
	t.Helper()
	select {
	case _, ok := <-ch:
		if ok {
			t.Error("channel delivered an event, want closed")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("channel not closed")
	}
}
