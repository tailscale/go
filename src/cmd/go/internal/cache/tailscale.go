// Copyright 2026 Tailscale Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// As of Go 1.28, cmd/dist compiles go_bootstrap against the bootstrap
// toolchain's standard library, which needn't be a Tailscale toolchain
// and so needn't have debug.TailscaleToolchainGitRev. See
// tailscale_bootstrap.go for how go_bootstrap gets the same salt.

//go:build !cmd_go_bootstrap

package cache

import "runtime/debug"

func init() {
	if rev, ok := debug.TailscaleToolchainGitRev(); ok {
		hashSalt = append(hashSalt, ' ')
		hashSalt = append(hashSalt, rev...)
	}
}
