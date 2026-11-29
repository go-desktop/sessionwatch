// Copyright (c) 2026, the go-desktop/sessionwatch authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause license that can be
// found in the LICENSE file.

//go:build !darwin && !linux && !windows

package sessionwatch

import (
	"context"
	"errors"
	"testing"
)

func TestWatchOtherIsUnsupported(t *testing.T) {
	ch, err := Watch(context.Background())
	if ch != nil || !errors.Is(err, ErrUnsupported) {
		t.Errorf("Watch = %v, %v; want nil, ErrUnsupported", ch, err)
	}
}
