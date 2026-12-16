# Semaphore examples for Everett

This repository has two Everett examples built on the same vendored
[`golang.org/x/sync/semaphore`](https://pkg.go.dev/golang.org/x/sync/semaphore)
snapshot from before its 2020 cancellation fix.

- **Flagship: request progress under a busy semaphore.** The workload only
  describes ordinary requests and a progress invariant. Plain tests pass.
  GoSim alone varies simulation seeds but not inputs and still passes. Everett
  generates the weights, hold times and deadlines and explores the schedule
  until it confirms a failure.
- **Quickstart: a canceled waiter strands the next one.** A small test that
  deliberately encodes the known failing sequence. It shows Everett's finding,
  exact replay and regression replay in seconds.

The bug is [golang/go#37852](https://github.com/golang/go/issues/37852). The
vendored [`upstream/semaphore.go`](upstream/semaphore.go) is the exact upstream
file at parent commit
[`cd5d95a`](https://github.com/golang/sync/commit/cd5d95a43a6e21273425c7ae415d3df9ea832eeb).
The fix is upstream commit
[`43a5402`](https://github.com/golang/sync/commit/43a5402ce75a95522677f77c619865d66b8c57ab),
"semaphore: unblock waiters when the front waiter cancels", applied here as
[`upstream-fix.patch`](upstream-fix.patch).

## Setup

Use Linux amd64 with Go and a C compiler. The example pins the workload and CLI
to the same Everett revision. The first build can take a while.

```sh
export GOTOOLCHAIN=go1.26.12
export GOWORK=off
GOBIN="$PWD/.gosim/bin" go install github.com/jalsol/everett/cmd/everett@v0.1.1-0.20261216201226-b3f049e89e69
go mod download all
everett=.gosim/bin/everett
```

## Flagship: finding the request that should have progressed

The workload in [`flagship/flagship_test.go`](flagship/flagship_test.go) holds a
long-lived reservation, then starts three concurrent requests at the same time.
Everett supplies each request's weight, hold time and deadline. A request that
fits the remaining capacity waits for the shared safety deadline; a request
that does not fit backs off with a short deadline. Every successful request
releases its weight. The property says that a request fitting in the remaining
capacity must acquire before the safety deadline. The workload does not name a
front waiter, a cancellation order or a failing weight. Because all three
requests arrive together, the simulation seed decides who queues first.

Plain `go test` runs the workload once with its local input fallback and passes:

```sh
go test ./flagship -run TestWeightedWorkload
```

GoSim alone varies the simulated schedule across seeds, but the local input
fallback is unchanged, so it also passes:

```sh
go tool gosim test -features rt -run TestWeightedWorkload -seeds 1-100 ./flagship
```

The simple random-input control in [`flagship/random_sim_test.go`](flagship/random_sim_test.go)
takes the same workload inputs from the simulator's random stream instead of
Everett's decision tape. It is compiled only under GoSim's `sim` build tag:

```sh
go tool gosim test -features rt -run TestWeightedRandom -seeds 1-100 ./flagship
```

That control finds 17 failing seeds in 100. Everett samples fresh input tapes
while no candidate has produced novelty evidence. Once a run violates the
property, that run becomes a corpus parent and later runs mutate its tape, with
every fourth run reserved for fresh exploration. In 100 candidate executions
Everett confirmed 37 violations; the first was candidate 4 (seed 4). Its inputs
gave capacity 20, a held weight of 1, and these requests:

| Request | Weight | Hold | Deadline | Acquire result |
| --- | ---: | ---: | ---: | --- |
| 0 | 9 | 4ms | 50ms safety | succeeded |
| 1 | 20 | 2ms | 7ms | `context deadline exceeded` |
| 2 | 4 | 4ms | 50ms safety | `context deadline exceeded` |

Request 1 did not fit the 19 unheld units, queued first, and timed out while
request 2 was waiting behind it. Request 2 did fit the remaining capacity, but
the old code removed the canceled front waiter without waking it. The seed
decided that request 1 queued before request 2; with the opposite order request
2 would have acquired first and no violation would be recorded. The workload did
not encode that order.

The first confirmed finding is checked in with its full evidence:

```
.gosim/findings/flagship/finding-1.json
.gosim/findings/flagship/finding-1-evidence.json
```

Inspect and replay it without running the workload:

```sh
.gosim/bin/everett inspect .gosim/findings/flagship/finding-1.json
.gosim/bin/everett replay --mode exact .gosim/findings/flagship/finding-1.json
```

Exact replay exits `1` and reports:

```
request 2 weight=4 deadline=50ms safety acquire=context deadline exceeded; capacity=20 held=1 free=19
```

Verify the upstream fix:

```sh
git apply upstream-fix.patch
.gosim/bin/everett replay --mode regression .gosim/findings/flagship/finding-1.json
git apply -R upstream-fix.patch
```

Regression replay exits `0`; the property is still exercised and now holds.

### Benchmark

Run all four modes with the same 100 candidate executions and the same workload:

```sh
./benchmark.sh
```

The script runs plain `go test` 100 times, GoSim alone for seeds 1-100, the
random-input control for seeds 1-100, and Everett with `--runs 100 --seeds 1-100`.
A local Linux amd64 run with Go 1.26.12 and GoSim v0.9.2 produced:

| Mode | What varies | Executions | Exit | Failures |
| --- | --- | ---: | ---: | ---: |
| plain `go test` | real scheduler, local inputs | 100 | 0 | 0 |
| GoSim alone | simulation seed, local inputs | 100 | 0 | 0 |
| GoSim + random inputs | simulation seed, random inputs | 100 | 1 | 17 failing seeds |
| Everett | generated inputs and simulation seed | 100 | 1 | 37 confirmed findings |

Everett reruns each violating candidate twice before keeping the finding. Those
confirmation runs verify reproducibility; the 100 is the search budget shared by
the four modes. The script writes its logs under `.gosim/benchmark/`.

A larger run with `RUNS=500 WALL=1200s ./benchmark.sh` confirmed 160 Everett
findings and 77 failing random seeds. Split into five 100-candidate blocks,
Everett confirmed 37, 35, 35, 24 and 29 findings; the random control failed on
17, 12, 18, 10 and 20 seeds in the corresponding blocks.

## Quickstart: a canceled waiter strands the next one

The workload in [`starvation_test.go`](starvation_test.go) declares one property:
after a request for 10 units is canceled while it is first in line, a following
request for 1 unit must succeed. With 9 units available, the old code leaves it
blocked until its own context is canceled. This workload deliberately encodes
that sequence, so it is the quickstart rather than a discovery example.

```sh
.gosim/bin/everett fuzz --test TestCancellation --seeds 1-3 --runs 3 --wall 60s --format text --output .gosim/findings/semaphore
```

The campaign exits `1` and retains three confirmed findings. The checked-in
findings are under `.gosim/findings/semaphore/everett-1372100986/`:

```
.gosim/findings/semaphore/everett-1372100986/finding-1.json
.gosim/findings/semaphore/everett-1372100986/finding-1-evidence.json
```

The recorded evaluation detail is:

```
large request canceled, 9 units available, acquire(1) returned context canceled
```

Plain `go test ./...` also observes this failure. Everett adds deterministic
scheduling and retained replay evidence. Inspect and replay a saved finding:

```sh
.gosim/bin/everett inspect .gosim/findings/semaphore/everett-1372100986/finding-1.json
.gosim/bin/everett replay --mode exact .gosim/findings/semaphore/everett-1372100986/finding-1.json
```

Exact replay exits `1` and reproduces the same evaluation detail. Verify the
upstream fix with regression replay:

```sh
git apply upstream-fix.patch
.gosim/bin/everett replay --mode regression .gosim/findings/semaphore/everett-1372100986/finding-1.json
git apply -R upstream-fix.patch
```

Regression replay exits `0`. The property is still exercised and now holds:
`large request canceled, 9 units available, acquire(1) returned <nil>`.

The previous checkout example remains available in this repository's history at
commit [`d2db232`](https://github.com/jalsol/everett-checkout-example/commit/d2db232).

[Everett user manual](https://github.com/jalsol/everett/blob/main/docs/user-manual.md#fuzz-an-ordinary-go-program)
