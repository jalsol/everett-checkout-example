# Find a stuck Go semaphore request

A semaphore limits how much work can run at once. In this [older implementation](upstream/semaphore.go),
canceling the first waiting request can leave the next one asleep even when
there is room. This example reproduces [Go issue 37852](https://github.com/golang/go/issues/37852).

## Set up once

From this repository's root on Linux amd64, with Go, Git and a C compiler, run

```sh
export GOTOOLCHAIN=go1.26.12 GOWORK=off
GOBIN="$PWD/.gosim/bin" go install github.com/jalsol/everett/cmd/everett@v0.1.1-0.20261216201226-b3f049e89e69
go mod download all
everett=.gosim/bin/everett
casefile=.gosim/findings/flagship/finding-1.json
```

Keep this shell open for the remaining commands.

## Replay the saved failure

```sh
"$everett" inspect "$casefile"
"$everett" replay --mode exact "$casefile"
```

Inspection reads the file. Replay runs the test. **Expect exit 1** on seed 4.
Of 20 units, 1 was reserved. A request for 20 timed out ahead of a request
for 4. The smaller request timed out too, despite 19 units being available.
The [evidence](.gosim/findings/flagship/finding-1-evidence.json) includes two reruns.

## Check the fix

```sh
git apply upstream-fix.patch
"$everett" replay --mode regression "$casefile"
git apply -R upstream-fix.patch
```

The [upstream fix](https://github.com/golang/sync/commit/43a5402ce75a95522677f77c619865d66b8c57ab)
wakes the next waiter. Look for `"result": "satisfied"` and exit 0 from replay.
The last command restores the bug. Exit 2 means the check was incomplete or invalid.

## Discover the failure

The [workload](flagship/flagship_test.go) starts three requests together.
Everett varies capacity, reservations, request sizes and timing. GoSim decides
which goroutine runs first. Every request that fits must succeed within 50 ms.

```sh
"$everett" fuzz --test TestWeightedWorkload --package ./flagship \
  --seeds 1-100 --runs 100 --wall 300s --format text
```

For a shorter demonstration, [TestCancellation](starvation_test.go) sets up
the known failure directly. This is why plain `go test ./...` can fail too.

```sh
"$everett" fuzz --test TestCancellation --seeds 1-3 --runs 3 --wall 60s --format text
```

## Compare search methods

```sh
bash benchmark.sh
```

The script runs 100 candidates per method and writes logs to `.gosim/benchmark`.
It replaces previous findings in that directory.

| Method | Inputs | Failing cases in the reference run |
| --- | --- | ---: |
| Plain Go | Three weight-1 requests | 0 |
| GoSim | Same inputs, different schedules | 0 |
| GoSim with [random inputs](flagship/random_sim_test.go) | Fresh random values | 17 |
| Everett | Fresh values and mutations of earlier cases | 37 |

Random inputs first failed on seed 2. Everett first failed on seed 4, then
explored variations of that failure. These counts measure repeated examples
of **one bug**. Everett also spends two extra runs confirming each failure.
Check the logs for errors or timeouts before comparing totals.

[Use Everett on your own code](https://github.com/jalsol/everett/blob/main/docs/user-manual.md)
