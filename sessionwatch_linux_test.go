// Copyright (c) 2026, the go-desktop/sessionwatch authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause license that can be
// found in the LICENSE file.

//go:build linux

package sessionwatch

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/go-freedesktop/logind"
)

func TestWatchLinuxMapsEveryEvent(t *testing.T) {
	old, oldLog := logindWatch, Logf
	defer func() { logindWatch, Logf = old, oldLog }()
	var b bytes.Buffer
	LogTo(&b)
	src := make(chan logind.Event, 6)
	logindWatch = func(context.Context) (<-chan logind.Event, error) { return src, nil }
	for _, e := range []logind.Event{logind.Lock, logind.Unlock, logind.Sleep, logind.Resume, logind.Shutdown, 77} {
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
	if b.Len() == 0 {
		t.Error("the active source was not logged")
	}
}

func TestWatchLinuxErrorsStayDistinguishable(t *testing.T) {
	old := logindWatch
	defer func() { logindWatch = old }()
	boom := errors.New("no system bus")
	logindWatch = func(context.Context) (<-chan logind.Event, error) { return nil, boom }
	ch, err := Watch(context.Background())
	if ch != nil || !errors.Is(err, boom) || errors.Is(err, ErrUnsupported) {
		t.Errorf("Watch = %v, %v; want the bus error, not ErrUnsupported", ch, err)
	}
	logindWatch = func(context.Context) (<-chan logind.Event, error) { return nil, logind.ErrUnsupported }
	if _, err = Watch(context.Background()); !errors.Is(err, ErrUnsupported) {
		t.Errorf("err = %v, want ErrUnsupported", err)
	}
}

// With no system bus (a container, a CI runner) the real call must fail, not
// hang or panic: the fail-closed path of every caller.
func TestWatchLinuxReal(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch, err := Watch(ctx)
	if err != nil {
		t.Logf("no logind here, fails closed: %v", err)
		return
	}
	cancel()
	for range ch {
	}
}
