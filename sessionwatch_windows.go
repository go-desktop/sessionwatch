// Copyright (c) 2026, the go-desktop/sessionwatch authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause license that can be
// found in the LICENSE file.

//go:build windows

package sessionwatch

import (
	"context"

	mswin "github.com/go-mswin/sessionwatch"
)

// winWatch is a seam the tests replace.
var winWatch = mswin.Watch

func watch(ctx context.Context) (<-chan Event, error) {
	mswin.Logf = Logf
	ch, err := winWatch(ctx)
	if err != nil {
		return nil, unsupported(err, mswin.ErrUnsupported)
	}
	return forward(ctx, ch, fromWindows), nil
}

func fromWindows(e mswin.Event) (Event, bool) {
	switch e {
	case mswin.Lock:
		return Lock, true
	case mswin.Unlock:
		return Unlock, true
	case mswin.Sleep:
		return Sleep, true
	case mswin.Resume:
		return Resume, true
	case mswin.Shutdown:
		return Shutdown, true
	}
	return 0, false
}
