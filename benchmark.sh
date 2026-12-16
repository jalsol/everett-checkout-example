#!/usr/bin/env bash
# Compare plain Go, GoSim alone, random inputs under GoSim and Everett.
set -u

cd "$(dirname "$0")"
runs=${RUNS:-100}
wall=${WALL:-300s}
everett=${EVERETT:-.gosim/bin/everett}
out=${OUT:-.gosim/benchmark}
export GOTOOLCHAIN=${GOTOOLCHAIN:-go1.26.12}
export GOWORK=${GOWORK:-off}

mkdir -p "$out"
rm -rf "$out/findings"

start=$(date +%s)
go test ./flagship -run '^TestWeightedWorkload$' -count="$runs" >"$out/plain.log" 2>&1
plain_status=$?
plain_seconds=$(( $(date +%s) - start ))
plain_failures=$(grep -c 'FAIL: TestWeightedWorkload' "$out/plain.log" || true)

start=$(date +%s)
go tool gosim test -features rt -run '^TestWeightedWorkload$' -seeds "1-$runs" ./flagship >"$out/gosim.log" 2>&1
gosim_status=$?
gosim_seconds=$(( $(date +%s) - start ))
gosim_failures=$(grep -c 'FAIL: TestWeightedWorkload' "$out/gosim.log" || true)

start=$(date +%s)
go tool gosim test -features rt -run '^TestWeightedRandom$' -seeds "1-$runs" ./flagship >"$out/random.log" 2>&1
random_status=$?
random_seconds=$(( $(date +%s) - start ))
random_failures=$(grep -c 'FAIL: TestWeightedRandom' "$out/random.log" || true)

if [ ! -x "$everett" ]; then
    echo "set EVERETT to the Everett binary (default: $everett)" >&2
    exit 2
fi

start=$(date +%s)
"$everett" fuzz --test TestWeightedWorkload --package ./flagship \
    --seeds "1-$runs" --runs "$runs" --wall "$wall" \
    --format json --output "$out/findings" >"$out/everett.json" 2>"$out/everett.err"
everett_status=$?
everett_seconds=$(( $(date +%s) - start ))
findings=0
if [ -d "$out/findings" ]; then
    findings=$(find "$out/findings" -name 'finding-*.json' ! -name '*-evidence.json' | wc -l)
fi

echo "executions: $runs per mode"
printf '%-16s exit=%-3s failures=%-3s time=%ss\n' 'plain go' "$plain_status" "$plain_failures" "$plain_seconds"
printf '%-16s exit=%-3s failures=%-3s time=%ss\n' 'goSim alone' "$gosim_status" "$gosim_failures" "$gosim_seconds"
printf '%-16s exit=%-3s failures=%-3s time=%ss\n' 'goSim + random' "$random_status" "$random_failures" "$random_seconds"
printf '%-16s exit=%-3s failures=%-3s time=%ss\n' 'everett' "$everett_status" "$findings" "$everett_seconds"
echo "logs: $out"
