#!/usr/bin/env python3
"""Compare a workspace export, a server-only export and the prepared source tree."""
from collections import defaultdict
import csv
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
INVENTORY = HERE.parent / "conductor/final-tagged/java-r-conductor.json"


def exports(path):
    pins = defaultdict(set)
    for row in json.loads(path.read_text())["dependencies"]:
        pins[row["module"]].add(row["version"])
    return pins


def manifest(out, probe):
    workspace = exports(probe / "workspace.json")
    scoped = exports(probe / "scoped.json")
    data = (probe / "workspace.json.runtime").read_text()
    if data != (probe / "scoped.json.runtime").read_text():
        raise ValueError("the two resolutions disagree on the runtime")
    runtime = {}
    for line in data.splitlines():
        module, version = line.split("\t")
        if module in runtime:
            raise ValueError(f"{module}: multiple runtime versions")
        runtime[module] = version
    out.writerow(["module", "workspace_versions", "server_runtime", "scoped_versions", "workspace_first"])
    for module in sorted(set(workspace) | set(scoped) | set(runtime)):
        versions = sorted(workspace[module])
        out.writerow([module, ",".join(versions), runtime.get(module, ""),
                      ",".join(sorted(scoped[module])), min(versions, default="-")])


def check(out, deps):
    with (HERE / "versions.tsv").open() as stream:
        modules = {r["module"]: r for r in csv.DictReader(stream, delimiter="\t")}
    sources = {}
    for path in deps.glob("*/*@*"):
        if not path.is_dir():
            continue
        name, version = path.name.split("@")
        module = path.parent.name + ":" + name
        if module in sources or modules[module]["server_runtime"] != version:
            raise ValueError(f"{module}: unexpected prepared source version")
        sources[module] = version
    if not sources:
        raise ValueError("no prepared sources")
    records = defaultdict(list)
    for f in json.loads(INVENTORY.read_text())["findings"]:
        coord = f.get("component", "")
        if f.get("origin") != "dependency" or not coord.startswith("pkg:maven/"):
            continue
        name, version = coord.removeprefix("pkg:maven/").split("@")
        module = name.replace("/", ":")
        if modules[module]["workspace_first"] != version:
            raise ValueError(f"{module}: inventory and first workspace pin differ")
        records[module].append(f["file"])

    out.writerow(["module", "records", "inventory", "runtime", "prepared", "scoped", "status"])
    for module, paths in sorted(records.items()):
        r = modules[module]
        pin, version = r["workspace_first"], r["server_runtime"]
        src = sources.get(module, "")
        if not version:
            status = "outside_runtime"
        elif not src:
            status = "no_source_archive"
        elif pin != src:
            status = "other_version"
        else:
            directory = deps / (module.replace(":", "/") + "@" + pin)
            if not all((directory / p).is_file() for p in paths):
                raise ValueError(f"{module}: missing inventory file in the prepared sources")
            status = "same_version_and_file"
        out.writerow([module, len(paths), pin, version, src, r["scoped_versions"], status])


if __name__ == "__main__":
    if len(sys.argv) != 3 or sys.argv[1] not in ("manifest", "check"):
        raise SystemExit("use compare.py manifest PROBE_OUTPUT or compare.py check PREPARED_DEPS")
    writer = csv.writer(sys.stdout, delimiter="\t", lineterminator="\n")
    (manifest if sys.argv[1] == "manifest" else check)(writer, Path(sys.argv[2]))
