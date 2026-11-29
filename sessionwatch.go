// Copyright (c) 2026, the go-desktop/sessionwatch authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause license that can be
// found in the LICENSE file.

// Package sessionwatch tells a process when the person at the machine has
// stepped away or come back: the screen was locked or unlocked, the machine is
// going to sleep or has woken, the machine is shutting down. A program that
// holds something unlocked (a decrypted container, an open vault, a mounted
// volume) closes it on Lock, Sleep or Shutdown.
//
// It is one API over three native sources, each its own module:
//
//   - Linux: systemd-logind over D-Bus, go-freedesktop/logind.
//   - Windows: session and power notifications, go-mswin/sessionwatch.
//   - macOS: screen-lock, sleep and session notifications,
//     go-macos/sessionwatch. They arrive on the main thread's run loop, which
//     the caller runs (objc.RunMainLoop).
//
// Every symbol exists on every platform; where there is no source Watch returns
// ErrUnsupported, so a cross-platform consumer needs no build tags.
//
// A caller that guards a secret fails closed: an error from Watch means "no
// detection", and the secret is not left unprotected. Which events arrive is
// the platform's: Linux and Windows deliver all five and keep delivering until
// the context ends; macOS delivers Lock (also for a login session switched
// out) and Sleep, one event, and then closes the channel. Treat Lock, Sleep and
// Shutdown as "gone" and ignore Unlock and Resume unless you need them.
package sessionwatch

import (
	"context"
	"errors"
	"fmt"
	"io"
)

// Event is something that happened to the session.
type Event int

// The events. Every source emits a subset; see the package documentation.
const (
	// Lock: the screen or session was locked (on macOS also: the login
	// session was switched out).
	Lock Event = iota + 1
	// Unlock: the screen or session was unlocked.
	Unlock
	// Sleep: the machine is going to sleep.
	Sleep
	// Resume: the machine woke.
	Resume
	// Shutdown: the machine is shutting down or the session is ending.
	Shutdown
)

// String names the event: "lock", "unlock", "sleep", "resume", "shutdown".
func (e Event) String() string {
	switch e {
	case Lock:
		return "lock"
	case Unlock:
		return "unlock"
	case Sleep:
		return "sleep"
	case Resume:
		return "resume"
	case Shutdown:
		return "shutdown"
	}
	return fmt.Sprintf("Event(%d)", int(e))
}

// Gone reports whether the event means the person has left: Lock, Sleep or
// Shutdown. It is what a program that closes its secret on departure tests.
func (e Event) Gone() bool { return e == Lock || e == Sleep || e == Shutdown }

// ErrUnsupported is returned where no session or power source is implemented
// (an operating system without one, or 32-bit Windows). Test it with
// errors.Is.
var ErrUnsupported = errors.New("sessionwatch: no session or power notification on this system")

// Logf says which source is active. The caller points it at the person's
// terminal; it is silent by default.
var Logf = func(format string, args ...any) {}

// LogTo makes Logf write one line per message to w.
func LogTo(w io.Writer) {
	Logf = func(format string, args ...any) {
		fmt.Fprintf(w, format+"\n", args...)
	}
}

// Watch reports the session's events on the returned channel and closes it
// when ctx ends or when the source goes away. It returns once the source is in
// place: an error means nothing is watched (the bus or window could not be
// reached or made, no run loop on macOS, no source at all: ErrUnsupported), and
// a caller that guards a secret treats it as "no detection" and fails closed.
// An error wrapping ErrUnsupported says the system has no source; any other is
// a source that exists and could not be reached.
func Watch(ctx context.Context) (<-chan Event, error) { return watch(ctx) }

// forward turns a source's events into ours, dropping those that map to none,
// and stops, closing the channel, when the source closes or ctx ends. It never
// blocks on a reader that has left: ctx ends the wait.
func forward[E any](ctx context.Context, in <-chan E, to func(E) (Event, bool)) <-chan Event {
	out := make(chan Event, 1)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case e, ok := <-in:
				if !ok {
					return
				}
				ev, keep := to(e)
				if !keep {
					continue
				}
				select {
				case out <- ev:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out
}

// unsupported maps a source's own "unsupported" error onto ours, keeping the
// source's text; any other error passes through unchanged.
func unsupported(err, source error) error {
	if errors.Is(err, source) {
		return fmt.Errorf("%w (%v)", ErrUnsupported, err)
	}
	return err
}
