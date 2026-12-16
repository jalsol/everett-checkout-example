#!/usr/bin/env bash
# Compare input-plus-schedule search with plain go test and GoSim alone.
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

start=$(date +%s)
go tool gosim test -features rt -run '^TestWeightedWorkload$' -seeds "1-$runs" ./flagship >"$out/gosim.log" 2>&1
gosim_status=$?
gosim_seconds=$(( $(date +%s) - start ))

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
printf '%-14s exit=%-3s findings=%-3s time=%ss\n' 'plain go' "$plain_status" 0 "$plain_seconds"
printf '%-14s exit=%-3s findings=%-3s time=%ss\n' 'goSim alone' "$gosim_status" 0 "$gosim_seconds"
printf '%-14s exit=%-3s findings=%-3s time=%ss\n' 'everett' "$everett_status" "$findings" "$everett_seconds"
echo "logs: $out"
