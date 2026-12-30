#!/usr/bin/env bash
# Run inside the scanner's cgroup (systemd scope or Docker). Refuse to
# start the clock unless the hard memory, swap and CPU limits are in force.
set -euo pipefail
out=$1
shift
cg=/sys/fs/cgroup$(cut -d: -f3 /proc/self/cgroup)
if [[ $(cat "$cg/memory.max") != 12884901888 || $(cat "$cg/memory.swap.max") != 0 ||
	$(cat "$cg/cpu.max") != '200000 100000' ]]; then
	echo "expected a 12 GiB, zero-swap, two-CPU cgroup" >&2
	exit 99
fi
export GOMAXPROCS=2
unset GOMEMLIMIT
touch "$out/started"
SECONDS=0
rc=0
timeout --kill-after=20s 7200 "$@" || rc=$?
echo "$SECONDS" >"$out/seconds"
cat "$cg/memory.peak" >"$out/peak"
cat "$cg/memory.swap.peak" >"$out/swap" || echo unknown >"$out/swap"
awk '$1 == "oom_kill" {print $2}' "$cg/memory.events" >"$out/oom"
echo "$rc" >"$out/exit"
exit "$rc"
