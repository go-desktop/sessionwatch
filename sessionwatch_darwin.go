// Copyright (c) 2026, the go-desktop/sessionwatch authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause license that can be
// found in the LICENSE file.

//go:build darwin

package sessionwatch

import (
	"context"

	macos "github.com/go-macos/sessionwatch"
)

// macWatch is a seam the tests replace.
var macWatch = macos.Watch

// watch hands macOS to go-macos/sessionwatch (distributed lock notification,
// NSWorkspace sleep and session notifications, polling fallback). The
// notifications need the main thread's run loop (objc.RunMainLoop), which the
// caller runs. That source reports one departure and closes.
func watch(ctx context.Context) (<-chan Event, error) {
	macos.Logf = Logf
	ch, err := macWatch(ctx)
	if err != nil {
		return nil, unsupported(err, macos.ErrUnsupported)
	}
	return forward(ctx, ch, fromMac), nil
}

// fromMac maps a login session switched out to Lock: the person is gone and the
// screen is no longer theirs.
func fromMac(e macos.Event) (Event, bool) {
	switch e {
	case macos.Lock, macos.Session:
		return Lock, true
	case macos.Sleep:
		return Sleep, true
	}
	return 0, false
}
