// Copyright (c) 2026, the go-desktop/sessionwatch authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause license that can be
// found in the LICENSE file.

//go:build windows

package sessionwatch

import (
	"context"
	"errors"
	"testing"

	mswin "github.com/go-mswin/sessionwatch"
)

func TestWatchWindowsMapsEveryEvent(t *testing.T) {
	old := winWatch
	defer func() { winWatch = old }()
	src := make(chan mswin.Event, 6)
	winWatch = func(context.Context) (<-chan mswin.Event, error) { return src, nil }
	for _, e := range []mswin.Event{mswin.Lock, mswin.Unlock, mswin.Sleep, mswin.Resume, mswin.Shutdown, "bogus"} {
		src <- e
	}
	close(src)
	ch, err := Watch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var got []Event
	for ev := range ch {
		got = append(got, ev)
	}
	want := []Event{Lock, Unlock, Sleep, Resume, Shutdown}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestWatchWindowsErrorsStayDistinguishable(t *testing.T) {
	old := winWatch
	defer func() { winWatch = old }()
	boom := errors.New("window could not be made")
	winWatch = func(context.Context) (<-chan mswin.Event, error) { return nil, boom }
	if _, err := Watch(context.Background()); !errors.Is(err, boom) || errors.Is(err, ErrUnsupported) {
		t.Errorf("err = %v, want the window error", err)
	}
	winWatch = func(context.Context) (<-chan mswin.Event, error) { return nil, mswin.ErrUnsupported }
	if _, err := Watch(context.Background()); !errors.Is(err, ErrUnsupported) {
		t.Errorf("err = %v, want ErrUnsupported", err)
	}
}

// The real hidden window and subscriptions, on a hosted runner's session.
func TestWatchWindowsReal(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch, err := Watch(ctx)
	if err != nil {
		t.Logf("no notification source here, fails closed: %v", err)
		return
	}
	cancel()
	for range ch {
	}
}
