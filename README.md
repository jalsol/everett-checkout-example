# Checkout example for Everett

This repository contains a small Go cart and two normal-program workloads that
fuzz its inputs and environment. The product package uses only the standard
library.

`ApplyDiscount` changes the cart total. A `Checkout` records the charge once;
a later discount leaves the recorded charge stale. The single-threaded workload
fuzzes a request sequence that starts with checkout, so Everett can find the
sequence that applies a discount afterward.

The product also owns an asynchronous checkout goroutine. The concurrent
workload fuzzes a small delay and lets the simulated scheduler decide whether
the async snapshot observes the discount before or after the charge is checked.

## Test the app by itself

From this repository's root:

```sh
GOWORK=off go test ./...
```

The harness is a separate module. Its workloads call `scenario.RunWorkload` and
also run with plain `go test`:

```sh
cd harness
GOWORK=off GOTOOLCHAIN=go1.26.12 go test
```

## Build the CLI and install the harness

The [harness](harness/checkout_test.go) imports the app and Everett's public
`scenario` package. The harness module already declares GoSim's tool dependency
and the pinned Everett version. From the repository root:

```sh
export GOTOOLCHAIN=go1.26.12
export GOWORK=off
GOBIN="$PWD/.gosim/bin" go install github.com/jalsol/everett/cmd/everett@v0.1.1-0.20261216183828-64438e3bf68e
cd harness
go mod download all
```

The harness has `gosim.json` with the `rt` feature. Everett builds the GoSim
worker for the harness package when it is first needed.

## Find the single-threaded sequence failure

```sh
../.gosim/bin/everett fuzz --test TestCartRequests --seeds 1-3 --runs 10 --wall 60s --format text
```

Exit code `1` means Everett confirmed a violation of `cart-charge` with two
exact reruns and retained its artifact. The text output prints a local replay
command. Keep retained output under `.gosim/`; GoSim's identity includes local
module files outside that directory.

## Find the application-owned concurrency failure

```sh
../.gosim/bin/everett fuzz --test TestCartConcurrent --seeds 1-8 --runs 16 --wall 60s --format text
```

The workload chooses a delay from fuzzed input. With no delay, the product's
goroutine races the discount and the simulated scheduler decides whether the
async snapshot records the stale total. A confirmed finding includes the seed
and input decisions needed to replay it.

## Inspect and replay a finding

Copy the artifact path printed after a confirmed violation, then run:

```sh
artifact='/path/from/the/fuzz/report'
../.gosim/bin/everett inspect "$artifact"
../.gosim/bin/everett replay --mode exact "$artifact"
```

`inspect` shows `artifact.program` with the seed, input decisions, fault
profile, property outcomes, coverage, lifecycle evidence and checksum. Exact
replay reproduces the violation on the same build and simulator identity.

## Verify a fix in regression mode

After changing `cart.go` so an applied discount also updates an already-recorded
charge, run the saved inputs against the new build:

```sh
../.gosim/bin/everett replay --mode regression "$artifact"
```

Regression mode keeps the recorded test, seed, input decisions, property catalog
and fault profile while allowing the build to change. It exits `0` when the
previously violated property is exercised and satisfied. Replaying the same
artifact with `--mode exact` on the fixed build exits `2` because the build
identity changed.

[User manual](https://github.com/jalsol/everett/blob/main/docs/user-manual.md#fuzz-an-ordinary-go-program)
