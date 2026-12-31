"""Usage: locked.py WORK OUT. Edges of the pinned uv.lock files for the prepared target."""
import re
import sys
import tomllib
from collections import defaultdict
from pathlib import Path

from packaging.markers import Marker

TARGET = {"implementation_name": "cpython", "implementation_version": "3.12.0", "os_name": "posix",
          "platform_machine": "x86_64", "platform_python_implementation": "CPython", "platform_release": "",
          "platform_system": "Linux", "platform_version": "", "python_full_version": "3.12.0",
          "python_version": "3.12", "sys_platform": "linux", "extra": ""}


def norm(name):
    return re.sub(r"[-_.]+", "-", name).lower()


def edges(lock):
    packages = defaultdict(list)
    for p in lock["package"]:
        packages[norm(p["name"])].append(p)
    root, = (p for ps in packages.values() for p in ps if set(p["source"]) & {"editable", "virtual"})
    pin = lambda p: "app" if p is root else f"{norm(p['name'])}@{p['version']}"
    seen, pending, found = set(), [(root, "")], defaultdict(set)
    while pending:
        parent, extra = pending.pop()
        if (pin(parent), extra) in seen:
            continue
        seen.add((pin(parent), extra))
        deps = parent.get("optional-dependencies", {}).get(extra, []) if extra else parent.get("dependencies", [])
        for dep in deps:
            if "marker" in dep and not Marker(dep["marker"]).evaluate(TARGET):
                continue
            child, = (p for p in packages[norm(dep["name"])] if dep.get("version") in (None, p["version"]))
            if pin(child) != pin(parent):
                found[pin(parent)].add(pin(child))
            pending += [(child, e) for e in ("", *dep.get("extra", ()))]
    return found


def main(work, out):
    for entry in ("python-r-moneyprinterturbo", "python-r-strix"):
        found = edges(tomllib.loads((work / "real" / entry / "app/uv.lock").read_text()))
        reached = {c for cs in found.values() for c in cs}
        prepared = {norm(n) + "@" + v for n, v in
                    (d.name.rsplit("@", 1) for d in (work / "real" / entry / "deps").iterdir())}
        if reached != prepared:
            raise ValueError(f"{entry}: lock only {sorted(reached - prepared)}, prepared only {sorted(prepared - reached)}")
        (out / entry).mkdir()
        (out / entry / "edges.tsv").write_text("".join(
            f"{p}\t{c}\n" for p in sorted(found) for c in sorted(found[p])))


if __name__ == "__main__":
    main(Path(sys.argv[1]), Path(sys.argv[2]))
