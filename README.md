# Semaphore cancellation example for Everett

This repository reproduces a real concurrency bug in
[`golang.org/x/sync/semaphore`](https://pkg.go.dev/golang.org/x/sync/semaphore).
The saved Everett findings and their full evidence are committed under
`.gosim/findings/`.

When the front waiter in a semaphore queue is canceled, the old code removes it
but does not wake later waiters. If the remaining tokens are enough for a later
waiter, that waiter still sleeps until its own context is done. The bug is
[golang/go#37852](https://github.com/golang/go/issues/37852). The vendored
[`upstream/semaphore.go`](upstream/semaphore.go) is the exact upstream file at
parent commit [`cd5d95a`](https://github.com/golang/sync/commit/cd5d95a43a6e21273425c7ae415d3df9ea832eeb).
The fix is upstream commit
[`43a5402`](https://github.com/golang/sync/commit/43a5402ce75a95522677f77c619865d66b8c57ab),
"semaphore: unblock waiters when the front waiter cancels", applied here as
`upstream-fix.patch`.

The workload in [`starvation_test.go`](starvation_test.go) declares one property:
after a request for 10 units is canceled while it is first in line, a following
request for 1 unit must succeed. With 9 units available, the old code leaves it
blocked until its own context is canceled.

## Reproduce

Build the CLI from the Everett checkout, then run this example with the pinned
toolchain:

```sh
export GOTOOLCHAIN=go1.26.12
export GOWORK=off
GOBIN="$PWD/.gosim/bin" go install github.com/jalsol/everett/cmd/everett@v0.1.1-0.20261216183828-64438e3bf68e
go mod download all
.gosim/bin/everett fuzz --test TestCancellation --seeds 1-3 --runs 3 --wall 60s --format text
```

The campaign exits `1` and retains three confirmed findings. Each finding has an
artifact and a separate evidence file:

```
.gosim/findings/everett-4095899878/finding-1.json
.gosim/findings/everett-4095899878/finding-1-evidence.json
```

The recorded evaluation detail is:

```
large request canceled, 9 units available, acquire(1) returned context canceled
```

Plain `go test ./...` can also observe the failure because this workload uses
real sleeps; Everett adds deterministic scheduling and retained replay evidence.

## Inspect and replay a saved finding

The committed artifacts can be read without running the workload:

```sh
.gosim/bin/everett inspect .gosim/findings/everett-4095899878/finding-1.json
.gosim/bin/everett replay --mode exact .gosim/findings/everett-4095899878/finding-1.json
```

Exact replay exits `1` and reproduces the same evaluation detail.

## Verify the upstream fix

Apply the checked-in upstream patch, then replay the saved artifact in regression
mode:

```sh
git apply upstream-fix.patch
.gosim/bin/everett replay --mode regression .gosim/findings/everett-4095899878/finding-1.json
```

Regression replay exits `0`. The property is still exercised and now holds:
`large request canceled, 9 units available, acquire(1) returned <nil>`.

Restore the failing baseline with:

```sh
git apply -R upstream-fix.patch
```

The previous checkout example remains available in this repository's history at
commit [`d2db232`](https://github.com/jalsol/everett-checkout-example/commit/d2db232).

[Everett user manual](https://github.com/jalsol/everett/blob/main/docs/user-manual.md#fuzz-an-ordinary-go-program)
