#!/usr/bin/env python3
"""Sample one capped Linux scanner and the Gradle daemon in its cgroup."""
from pathlib import Path
import sys
import time


def gradle_rss(group):
    total = 0
    for pid in (group / "cgroup.procs").read_text().split():
        process = Path("/proc") / pid
        try:
            if (process / "comm").read_text().strip() != "java":
                continue
            args = (process / "cmdline").read_bytes().split(b"\0")
            if b"org.gradle.launcher.daemon.bootstrap.GradleDaemon" in args:
                total += int(fields(process / "status")["VmRSS"])
        except (OSError, KeyError):
            continue
    return total


def fields(path):
    return {f[0].rstrip(":"): f[1] for f in map(str.split, path.read_text().splitlines()) if len(f) >= 2}


def sample(pid, binary):
    process = Path("/proc") / str(int(pid))
    group = Path("/sys/fs/cgroup") / (process / "cgroup").read_text().strip().split(":")[-1].lstrip("/")
    if ((group / "memory.max").read_text().strip() != str(12 << 30)
            or (group / "memory.swap.max").read_text().strip() != "0"
            or (process / "comm").read_text().strip() != "crypto-finder"
            or not (process / "exe").samefile(binary)):
        raise SystemExit("Expected the specified crypto-finder binary with 12 GiB and zero swap")
    token = (process / "stat").read_text().split()[21]
    print("unix_s\tresident_kib\thigh_water_kib\tanon_bytes\tfile_bytes\tcurrent_bytes\tpeak_bytes\tgradle_rss_kib",
          flush=True)
    while True:
        try:
            if (process / "stat").read_text().split()[21] != token:
                break
            status, stat = fields(process / "status"), fields(group / "memory.stat")
            print(int(time.time()), status["VmRSS"], status["VmHWM"], stat["anon"], stat["file"],
                  (group / "memory.current").read_text().strip(), (group / "memory.peak").read_text().strip(),
                  gradle_rss(group), sep="\t", flush=True)
            time.sleep(5)
        except (OSError, KeyError, IndexError):
            break


if __name__ == "__main__":
    if len(sys.argv) != 3:
        raise SystemExit("usage: sample.py PID BINARY")
    sample(*sys.argv[1:])
