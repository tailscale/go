// Copyright 2026 Tailscale Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This is the go_bootstrap counterpart of tailscale.go.
//
// As of Go 1.28, cmd/dist compiles go_bootstrap against the bootstrap
// toolchain's standard library, which needn't be a Tailscale toolchain
// and so needn't have debug.TailscaleToolchainGitRev. But go_bootstrap
// must still use the same cache salt as the final cmd/go: dist builds
// the toolchain with go_bootstrap and then asks the final cmd/go whether
// anything is stale, and differing salts make everything look stale.
//
// So read the rev from the same source file that CI and Nix rewrite
// (src/runtime/debug/mod.go), which is what the final cmd/go is
// compiled with.

//go:build cmd_go_bootstrap

package cache

import (
	"bytes"
	"os"
	"path/filepath"

	"cmd/go/internal/cfg"
)

func init() {
	if rev, ok := tailscaleToolchainGitRevFromSource(); ok {
		hashSalt = append(hashSalt, ' ')
		hashSalt = append(hashSalt, rev...)
	}
}

// tailscaleToolchainGitRevFromSource returns the value of the
// tailscaleGitRev constant in $GOROOT/src/runtime/debug/mod.go, using
// the same placeholder rule as debug.TailscaleToolchainGitRev.
func tailscaleToolchainGitRevFromSource() (rev string, ok bool) {
	src, err := os.ReadFile(filepath.Join(cfg.GOROOT, "src", "runtime", "debug", "mod.go"))
	if err != nil {
		return "", false
	}
	const prefix = "\nconst tailscaleGitRev = `"
	_, after, found := bytes.Cut(src, []byte(prefix))
	if !found {
		return "", false
	}
	val, _, found := bytes.Cut(after, []byte("`"))
	if !found || len(val) == 0 || val[0] == 'T' {
		return "", false
	}
	return string(val), true
}
