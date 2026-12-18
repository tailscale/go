# Tailscale Go 1.28 fork preparation

Status report for rebasing Tailscale's patches onto upstream Go 1.28.

- **New branch:** `tailscale.go1.28` (prepared locally as
  `bradfitz/tailscale.go1.28`). It now tracks upstream
  **`release-branch.go1.28`** and is at **`go1.28rc1`** as of
  2026-12-18. It was first created from upstream `master` at
  `792854237a` ("os: retry EINTR in Chtimes", 2026-11-30), during the
  freeze but before the release branch was cut, so that we could start
  testing early. See the follow-ups log for the merges since then.
- **Source branch:** `tailscale.go1.27` (40 non-merge commits on top of
  its upstream merge-base, `go1.27.4`).
- **Result:** 19 commits. Of the other 21 tailscale.go1.27 commits, 18
  were dropped as already upstream, 1 was folded into another commit,
  and 2 (the 1.27 report) are replaced by this file. Every commit has
  `[tailscale]` in its title and an `Updates tailscale/go#nnn` reference.

## Patches carried onto tailscale.go1.28

| Patch | Issue | Notes |
|---|---|---|
| runtime: add func TailscaleCurrentP | [#109](https://github.com/tailscale/go/issues/109) | clean pick |
| runtime: add TailscaleNumTimers for metrics | [#141](https://github.com/tailscale/go/issues/141) | clean pick |
| cmd/link: add opt-in mechanism to fail if reflect is used | [#115](https://github.com/tailscale/go/issues/115) | clean pick |
| os: disable pidfd on Android | [#99](https://github.com/tailscale/go/issues/99) | clean pick |
| runtime/debug: embed Tailscale toolchain git rev | [#49](https://github.com/tailscale/go/issues/49) | clean pick |
| net: add TCP socket creation/close hooks to SockTrace API | [#58](https://github.com/tailscale/go/issues/58) | clean pick |
| net, net/http: add enforcement hooks | [#55](https://github.com/tailscale/go/issues/55) | clean pick |
| net/http: add SetResponseWriteEnforcer | [#55](https://github.com/tailscale/go/issues/55) | **ported**, see "Port notes" below |
| .github: add Tailscale .github files | [#47](https://github.com/tailscale/go/issues/47) | **reworked**: tailscale.go1.27's immutable-releases fix (`d6f02654cf`) folded in, and the workflow is now branch-agnostic. See "CI" below |
| cmd/go/internal/test: add opt-in file hashing instead of modtime for test caching (w/ git) | [#150](https://github.com/tailscale/go/issues/150) | **ported**, see "Port notes" below |
| cmd/go: add -cachebinary build flag | [#149](https://github.com/tailscale/go/issues/149) | conflict resolved. Upstream [CL 739161](https://go-review.googlesource.com/c/go/+/739161) is still open at patchset 4, the version we carry |
| cmd/go: set "tailscale_go" build tag | [#164](https://github.com/tailscale/go/issues/164) | clean pick |
| cmd/go: include tailscale.toolchain.rev in build cache salt | [#166](https://github.com/tailscale/go/issues/166) | **ported**, see "Port notes" below |
| runtime: add TailscaleReadStackStats for per-goroutine stack info | [#184](https://github.com/tailscale/go/issues/184) | **ported**, see "Port notes" below |
| runtime, runtime/metrics: add goroutine stack size metrics | [#184](https://github.com/tailscale/go/issues/184) | clean pick |
| runtime, runtime/metrics, time: add zombie timer metrics and Timer.TailscaleRelease | [#141](https://github.com/tailscale/go/issues/141) | **ported**, see "Port notes" below |
| context: optionally release the timer when a timeout context is canceled | [#141](https://github.com/tailscale/go/issues/141) | clean pick |
| runtime, runtime/metrics: add func zombie timer lifetime metrics | [#141](https://github.com/tailscale/go/issues/141) | clean pick |
| internal/poll: fall back to accept on linux/arm without accept4 | [#195](https://github.com/tailscale/go/issues/195) | clean pick |

We kept the patch series as separate commits rather than squashing them
per issue, because each one is a self-contained change with its own
commit message.

## Port notes

Upstream changes in Go 1.28 that required more than a mechanical pick:

- **cmd/dist bootstraps cmd/go with the bootstrap toolchain.** In 1.28,
  dist lists cmd/go and each `cmd/go/internal/...` package explicitly in
  `bootstrapDirs` (`src/cmd/dist/buildtool.go`) and compiles
  `go_bootstrap` against the *bootstrap* toolchain's standard library.
  This broke two patches:
  - #150: the new `cmd/go/internal/githash` package had to be added to
    `bootstrapDirs`.
  - #166: `cmd/go/internal/cache/tailscale.go` calls
    `debug.TailscaleToolchainGitRev`, which doesn't exist when
    bootstrapping from upstream Go. Excluding that file from
    `go_bootstrap` (`//go:build !cmd_go_bootstrap`) compiles, but then
    `go_bootstrap` and the final cmd/go disagree on the cache salt
    whenever the rev placeholder has been replaced. dist's final
    staleness check then fails with "stale dependency:
    internal/goarch" for every command. That would have broken every CI
    release build while local builds, which leave the placeholder alone,
    still passed. The fix is a new `cache/tailscale_bootstrap.go`
    (`cmd_go_bootstrap` only) that reads the rev constant out of
    `$GOROOT/src/runtime/debug/mod.go`, the same file CI and Nix sed, so
    both binaries compute the same salt. Verified by building with the
    placeholder replaced, as CI does.
- **runtime `g` struct reorganized** (new `waitingG` type, `writebuf`
  removed, `cgoCtxt` changed to a pointer). #184's three `uint8` fields
  (`tsMaxStackOrder`, `tsStackGrowths`, `tsStackShrinks`) moved from
  before `sig` to after `runningCleanups`. That is still 3 bytes of
  what would otherwise be alignment padding (five 1-byte fields after
  `lockedm`, followed by a pointer), so `g` doesn't grow.
  `TestSizeof` passes.
- **time: Timer copy detection** (upstream `f6ddbafcf0`, golang/go#73886)
  replaced `Timer.initTimer bool` with a `self *Timer` pointer and a
  `checkValid` method. #141's `TailscaleRelease` now calls
  `t.checkValid("TailscaleRelease")`, so it also panics on copied
  timers.
- **net/http** (#55):
  - `http2.ServerRequest` no longer has `MultipartForm` (upstream
    `bb85f98587` consolidated multipart cleanup across HTTP versions),
    and the HTTP/2 request conversion moved to
    `Server.serveHTTP2Conn` in `http2server.go`.
    `tailscale_http2.go`'s `requestFromHTTP2ServerRequest` was updated
    to match.
  - The net/http test harness renamed `run` to `runSynctest` /
    `runNoSynctest` (upstream `83d160a76a`) and gained an **HTTP/3**
    mode. HTTP/3 (`net/http/internal/http3`, moved from x/net) can only
    be enabled from net/http's own tests in 1.28
    (`Protocols.SetHTTP3` is in `export_test.go`). The response-write
    enforcer isn't wired into it, so `TestSetResponseWriteEnforcer`
    skips h3. Upstream isn't making HTTP/3 public in Go 1.28, so no
    HTTP/3 hook is needed.
- **cmd/go: print flags in -h** (upstream `21efdeed18`) added usage
  strings to every build flag. `-cachebinary` (#149) got one too.

## Patches dropped (already upstream in Go 1.28)

These were cherry-picks of upstream CLs that have since landed on master.
Twelve match upstream's patch exactly (`git cherry`). For the lazy-hpack
backport, `git apply --reverse --check` confirmed that master's vendored
copy already has it. The other five (marked †) carry the same change as
upstream, and we checked each with `git range-diff`. Upstream's versions
differ only in tests, doc/next notes, or imports, or (for `b35e1f9be3`)
were rebased onto an unrelated upstream fix.

| Patch (tailscale.go1.27) | Upstream commit on master | Issue |
|---|---|---|
| cmd/compile: use pointer-size alignment for stack object records | `5d29d80b6c` | none (golang/go#80668) |
| net/http/internal/http2: let Transport's request-write goroutine exit early | `3c0665e551` | none |
| net/http/internal/http2: release handler write buffers when idle | `128a36cf03` | none |
| vendor/golang.org/x/net: backport lazy hpack table maps | vendored x/net (`fd4c9ad54137`) includes x/net `99c3b0a8f463` | [#181](https://github.com/tailscale/go/issues/181) |
| net/http/internal/http2: don't use a per-Server error channel pool | `0d6e66c455` | [#174](https://github.com/tailscale/go/issues/174) |
| net/http/internal/http2: don't shrink HPACK decoder table before SETTINGS ack | `2c31595783` | [#180](https://github.com/tailscale/go/issues/180) |
| crypto/tls: don't pin record-sized buffers while blocked in Read | `0d1836382f` | [#174](https://github.com/tailscale/go/issues/174) |
| net/http/internal/http2: turn Framer.getReadBuf func field into a method | `94819a5099` | [#174](https://github.com/tailscale/go/issues/174) |
| net/http: don't pin bufio buffers on idle HTTP/1 keep-alive connections † | `e2a74e80b2` | [#174](https://github.com/tailscale/go/issues/174) |
| net/http/internal/http2: don't pin frame-sized read buffers on idle conns | `3127f7b441` | [#174](https://github.com/tailscale/go/issues/174) |
| net/http/internal/http2: don't pin frame-sized write buffers on idle conns | `64c0b14cf3` | [#174](https://github.com/tailscale/go/issues/174) |
| net/http: fix two bugs from CL 828504 † | `b35e1f9be3` | [#174](https://github.com/tailscale/go/issues/174) |
| net/http/internal/http2: let the server's serve goroutine exit when idle † | `5c51011e82` | [#174](https://github.com/tailscale/go/issues/174) |
| net/http/internal/http2: do some follow-ups to serve parking change | `0ac31b68d0` | [#174](https://github.com/tailscale/go/issues/174) |
| net/http: don't pin bufio buffers on conns handed off to HTTP/2 | `a081f7d1fa` | [#174](https://github.com/tailscale/go/issues/174) |
| net/http: don't cancel request contexts on idle unencrypted HTTP/2 conns † | `ffd88e127c` | [#174](https://github.com/tailscale/go/issues/174) |
| net/http/internal/http2: replace parkMu with a single atomic word | `43c20904ff` | [#174](https://github.com/tailscale/go/issues/174) |
| cmd/compile: record method indices before encoding a named type † | `2c3c1caad2` | none (golang/go#81188) |
| .github/workflows: fix release creation for immutable releases | folded into the `.github` commit | [#47](https://github.com/tailscale/go/issues/47) |
| Tailscale-Go.1.27.md (2 commits) | replaced by this file | n/a |

## Audit: tailscale.go1.27 vs upstream go1.27.4

Method: diffed `origin/tailscale.go1.27` against its merge-base with
upstream `release-branch.go1.27` (`go1.27.4`, `7b2881024c`) and checked
that every changed file is touched by one of the 40 carried non-merge
commits.

- **Result: clean.** All 70 changed files map to known commits. No
  changes were smuggled in via merge commits.
- `tailscale.go1.26` has no carried commits missing from
  `tailscale.go1.27`.
- **Tracking-issue gaps.** Our convention is one open tailscale/go
  issue per divergence, but these 1.27 commits never got a tailscale/go
  issue:
  1. `cmd/compile: use pointer-size alignment for stack object records`
     (golang/go#80668)
  2. `net/http/internal/http2: let Transport's request-write goroutine exit early`
  3. `net/http/internal/http2: release handler write buffers when idle`
  4. `cmd/compile: record method indices before encoding a named type`
     (golang/go#81188)

  All four are upstream in 1.28 and dropped here, so no new issues are
  needed. Every patch carried on tailscale.go1.28 has an open tracking
  issue.
- **Label gaps:**
  - [#184](https://github.com/tailscale/go/issues/184) has no labels at
    all (missing `tsgo`).
  - [#141](https://github.com/tailscale/go/issues/141) still lacks
    `tsgo`, as noted in the 1.27 report.
  - The `ts27` labels suggested in the 1.27 report were never added.
  - [#149](https://github.com/tailscale/go/issues/149)'s title still
    says `-cachelink`, but the flag is now `-cachebinary`.

## CI

`.github/workflows/build.yml` is now meant to be **identical on every
live `tailscale.go1.NN` branch**, so we can keep cutting
tailscale.go1.27 builds (for `go.toolchain.rev` in tailscale.com) while
also building tailscale.go1.28 (for `go.toolchain.next.rev`):

- `on.push.branches` matches `tailscale.go1.*` instead of one hard-coded
  branch. GitHub uses each branch's own copy of the file for its pushes,
  so this isn't required for 1.27 and 1.28 to coexist. It just keeps
  the file identical on every branch.
- The `workflow_dispatch` `ref` input is optional. When empty, it builds
  the head of the branch picked in "Use workflow from" rather than a
  hard-coded `tailscale.go1.27`.
- A new `resolve` job turns the ref into a full commit SHA once. Every
  job builds, stamps (`tailscaleGitRev`), names, and publishes that SHA.
  `tool/gocross` only downloads `releases/download/build-<full sha>/`.
  Before, a dispatch with a branch name created a release called
  `build-tailscale.go1.27`, which gocross could never find, and since
  releases are immutable, a second such dispatch couldn't recreate it.
- The bootstrap toolchain is pinned with `actions/setup-go` (Go
  `1.26.x`, the minimum for 1.28 and above the 1.24.6 that 1.27
  needs). Before, the workflow relied on the runner image's default Go,
  which only became 1.26 on 2026-11-18.
- actionlint passes.

The same file is on a separate branch for tailscale.go1.27,
`bradfitz/go1.27-ci` (one commit on top of `origin/tailscale.go1.27`).

To point tailscale.com's "next" toolchain at 1.28 once
`tailscale.go1.28` is pushed and CI has published its release: put
`tailscale.go1.28` in `go.toolchain.next.branch` and run
`TS_GO_NEXT=1 ./pull-toolchain.sh`.

## Validation

All with the fork built by `make.bash` on linux/amd64, bootstrapped with
go1.27.1:

- `make.bash` succeeds both with the rev placeholder left alone and with
  it replaced, as CI does.
- **tsgotest:** all 17 tests pass, including TestIssue166 (run with the
  placeholder replaced). Four of them are new, on tsgotest branch
  `bradfitz/tsgo128`:
  - `TestIssue184_RuntimeTailscaleReadStackStats`: exercises the
    relocated `g` fields via the growth counter.
  - `TestIssue184_StackMetrics`, `TestIssue141_TimerMetrics`: the
    fork's runtime/metrics entries are registered and readable.
  - `TestIssue141_TimerTailscaleRelease`: a released timer drops its
    func's captures while a merely stopped one (the control) doesn't,
    plus the misuse panics. Run 20 times with no flakes.
- In-tree, all passing:
  - `go test -short` for runtime (with `-skip TestAtomicAlignment`),
    runtime/metrics, runtime/debug, time, context, net, net/http,
    internal/poll, os, cmd/link, cmd/go, cmd/go/internal/cache and
    cmd/go/internal/work.
  - Separately, `GO111MODULE=off` for runtime's `TestAtomicAlignment`,
    `TestSizeof` and the Tailscale tests (the module-mode failure is a
    quirk of this machine).
- Not run: the full `all.bash`. CI runs it on push.

## Follow-ups

- [x] 2026-12-01: pushed as `tailscale.go1.28` (`4e498184e1`). CI
      published `build-4e498184e1908ce37db559fa24e965fb5cc2d2de`, and the
      downloaded toolchain reports the stamped rev.
- [ ] Point tailscale.com's `go.toolchain.next.branch` / `.next.rev`
      at `tailscale.go1.28`.
- [ ] Push `bradfitz/go1.27-ci` to `tailscale.go1.27` (or open a PR) so
      the workflow is the same on both branches.
- [ ] Push tsgotest `bradfitz/tsgo128`, which builds on the unpushed
      `bradfitz/accept4`.
- [ ] Close [#174](https://github.com/tailscale/go/issues/174),
      [#180](https://github.com/tailscale/go/issues/180) and
      [#181](https://github.com/tailscale/go/issues/181) once 1.28 is
      the main toolchain (they are still carried on tailscale.go1.27).
- [ ] Labels: add `tsgo` to #184 and #141. Add `ts28` (and the missing
      `ts27`) to the carried issues: #47, #49, #55, #58, #99, #109,
      #115, #141, #149, #150, #164, #166, #184, #195. Retitle #149 to
      `-cachebinary`.
- [x] 2026-12-10: merged upstream master (267 commits, through
      `aeff46aef2`); `release-branch.go1.28` still not cut. Clean
      textual merge. One follow-up commit: upstream `97a6ae621a`
      added a `tooltags.txt` check that the wasm.* tags end the
      ToolTags list, which our `tailscale_go` tag (#164) broke; the
      check now accepts a trailing tag. Rebuilt with the rev placeholder
      replaced; tsgotest (17/17) and the in-tree tests listed under
      Validation pass, cmd/go on a cold build cache.
- [x] 2026-12-18: merged upstream `release-branch.go1.28` at
      **`go1.28rc1`** (87 commits on top of `aeff46aef2`, which the
      release branch already contains, so no master-only commits are
      carried). No conflicts and no fixups needed. Our diff against
      `go1.28rc1` touches exactly the 56 files our patches account for.
      Rebuilt with the rev placeholder replaced; tsgotest (17/17) and
      the in-tree tests listed under Validation pass, including cmd/go,
      all on a scratch build cache.
- [x] 2026-12-18: cherry-picked tailscale.go1.27
      [PR #202](https://github.com/tailscale/go/pull/202) (`9e2a3199de`,
      "runtime: snapshot timer metrics together, deflake zombie tests",
      #141) while it was still out for review. It applied cleanly, with
      `metrics.go` auto-merged. The Tailscale runtime tests pass 30 times
      in a row, also at GOMAXPROCS 1, 2 and 8, and the previously flaky
      zombie lifetime/metrics tests pass 300 times in a row. If review
      changes #202 before it merges, re-pick the final version here.
- [ ] Merge upstream `release-branch.go1.28` for later RCs and go1.28.0.
