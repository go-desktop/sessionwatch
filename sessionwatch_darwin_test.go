// Copyright (c) 2026, the go-desktop/sessionwatch authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause license that can be
// found in the LICENSE file.

//go:build darwin

package sessionwatch

import (
	"context"
	"errors"
	"testing"

	macos "github.com/go-macos/sessionwatch"
)

func TestWatchDarwinMapsEveryEvent(t *testing.T) {
	old := macWatch
	defer func() { macWatch = old }()
	src := make(chan macos.Event, 4)
	macWatch = func(context.Context) (<-chan macos.Event, error) { return src, nil }
	for _, e := range []macos.Event{macos.Lock, macos.Sleep, macos.Session, "bogus"} {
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
	want := []Event{Lock, Sleep, Lock}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestWatchDarwinErrorsStayDistinguishable(t *testing.T) {
	old := macWatch
	defer func() { macWatch = old }()
	macWatch = func(context.Context) (<-chan macos.Event, error) { return nil, macos.ErrNotDelivered }
	if _, err := Watch(context.Background()); !errors.Is(err, macos.ErrNotDelivered) || errors.Is(err, ErrUnsupported) {
		t.Errorf("err = %v, want ErrNotDelivered", err)
	}
	macWatch = func(context.Context) (<-chan macos.Event, error) { return nil, macos.ErrUnsupported }
	if _, err := Watch(context.Background()); !errors.Is(err, ErrUnsupported) {
		t.Errorf("err = %v, want ErrUnsupported", err)
	}
}

// Without the main thread's run loop (a test binary has none) the real source
// either says so or falls back to polling; it must neither hang nor panic.
func TestWatchDarwinReal(t *testing.T) {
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
