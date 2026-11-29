// Copyright (c) 2026, the go-desktop/sessionwatch authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause license that can be
// found in the LICENSE file.

//go:build !darwin && !linux && !windows

package sessionwatch

import "context"

func watch(context.Context) (<-chan Event, error) { return nil, ErrUnsupported }
