// Copyright (c) 2026, the go-desktop/sessionwatch authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause license that can be
// found in the LICENSE file.

//go:build linux

package sessionwatch

import (
	"context"

	"github.com/go-freedesktop/logind"
)

// logindWatch is a seam the tests replace.
var logindWatch = logind.Watch

func watch(ctx context.Context) (<-chan Event, error) {
	ch, err := logindWatch(ctx)
	if err != nil {
		return nil, unsupported(err, logind.ErrUnsupported)
	}
	Logf("sessionwatch: systemd-logind (org.freedesktop.login1)")
	return forward(ctx, ch, fromLogind), nil
}

func fromLogind(e logind.Event) (Event, bool) {
	switch e {
	case logind.Lock:
		return Lock, true
	case logind.Unlock:
		return Unlock, true
	case logind.Sleep:
		return Sleep, true
	case logind.Resume:
		return Resume, true
	case logind.Shutdown:
		return Shutdown, true
	}
	return 0, false
}
