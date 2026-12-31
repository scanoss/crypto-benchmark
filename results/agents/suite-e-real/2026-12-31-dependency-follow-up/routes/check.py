"""Check the reported routes of the dependency findings against the source.

check.py collect COHORT=DIR... > routes.jsonl
    Take the routes from inventories written by `cbench agent-inventory --routes`.
check.py verify WORK OUT
    Write steps.tsv and summary.tsv from routes.jsonl and the prepared sources.

A step is confirmed when the line the route gives, in the file of the previous
step, names the function that the step enters. A step without a line is an
import, confirmed when that file names the imported module. This finds a wrong
line or function. It does not prove that the call runs.
"""
import json
import re
import sys
from collections import Counter
from pathlib import Path

HERE = Path(__file__).resolve().parent


def pep503(pin):
    name, version = pin.rsplit("@", 1)
    return re.sub(r"[-_.]+", "-", name) + "@" + version


class Source:
    def __init__(self, work, entry):
        self.app, self.deps, self.cache = work / "real" / entry / "app", {}, {}
        base = work / "real" / entry / "deps"
        for folder in base.rglob("*@*"):
            if folder.is_dir():
                name = str(folder.relative_to(base))
                name = name.replace("/", ":") if entry.startswith("java") else name
                name = pep503(name) if entry.startswith("python") else name
                self.deps.setdefault(name.lower(), folder)

    def lines(self, step):
        purl, file = step.get("component", ""), step.get("file", "")
        if (purl, file) not in self.cache:
            root = self.app
            if purl:
                kind, name = purl.removeprefix("pkg:").split("?")[0].split("/", 1)
                name = name.replace("%2B", "+")
                name = name.replace("/", ":", 1) if kind == "maven" else name
                name = pep503(name) if kind == "pypi" else name
                root = self.deps.get(name.lower())
            # Some Go answers put the end of the module path before the file.
            path = root / re.sub(r"^\S*@v[^/]*/", "", file) if root else None
            self.cache[purl, file] = path.read_text(errors="replace").splitlines() if path and path.is_file() else None
        return self.cache[purl, file]


def spellings(function):
    parts = [p for p in re.split(r"[./]", re.sub(r"<module>|[*()]", "", function)) if p]
    if len(parts) > 1 and parts[-1] in ("<init>", "<clinit>", "__init__"):
        return {parts[-2].split("$")[-1], "this(", "super("}
    return {parts[-1]} if parts else {""}


def verify(source, caller, step):
    lines = source.lines(caller)
    if lines is None:
        return "no_source"
    at = step.get("called_at")
    text = lines[at - 1] if at and at <= len(lines) else "" if at else "\n".join(lines)
    named = any(name in text for name in spellings(step["function"]))
    return ("call" if at else "import") if named else "not_named"


def collect(cohorts):
    for cohort, folder in (c.split("=", 1) for c in cohorts):
        for file in sorted(Path(folder).glob("*.json")):
            for f in json.loads(file.read_text())["findings"]:
                if f["origin"] == "dependency" and f["reachability"] == "reachable":
                    print(json.dumps({
                        "cohort": cohort, "entry": file.stem, "id": f["id"], "component": f["component"],
                        "depth": "transitive" if len(f.get("dependency_path") or ()) > 1 else "direct",
                        "file": f["file"], "line": f["start_line"], "algorithm": f.get("algorithm", ""),
                        "route": f.get("route") or []}, separators=(",", ":")))


def main(work, out):
    sources, totals, steps = {}, {}, Counter()
    for line in (HERE / "routes.jsonl").read_text().splitlines():
        f = json.loads(line)
        entry, route = f["entry"], f["route"]
        source = sources.setdefault(entry, Source(work, entry))
        c = totals.setdefault((f["cohort"], entry, f["depth"]), Counter())
        c["findings"] += 1
        if not route:
            continue
        marks = []
        for a, b in zip(route, route[1:]):
            marks.append(verify(source, a, b))
            steps[f["cohort"], entry, marks[-1], a["function"], a.get("file", ""), b.get("called_at", 0), b["function"]] += 1
        c.update(marks)
        c.update(routes=1, from_app=not route[0].get("component"), steps=len(marks),
                 confirmed=all(m in ("call", "import") for m in marks))
    columns = "findings routes from_app confirmed steps call import not_named no_source".split()
    with (out / "summary.tsv").open("w") as stream:
        print("cohort", "entry", "depth", *columns, sep="\t", file=stream)
        for key, c in sorted(totals.items()):
            print(*key, *(c[k] for k in columns), sep="\t", file=stream)
    with (out / "unconfirmed.tsv").open("w") as stream:
        print("cohort entry result caller file line callee routes".replace(" ", "\t"), file=stream)
        for key, n in sorted(steps.items()):
            if key[2] in ("not_named", "no_source"):
                print(*key, n, sep="\t", file=stream)


if __name__ == "__main__":
    if sys.argv[1] == "collect":
        collect(sys.argv[2:])
    else:
        main(Path(sys.argv[2]), Path(sys.argv[3]))
