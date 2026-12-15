"""List native evidence for every Suite D input, including negative controls."""
import csv
import json
from collections import defaultdict
from pathlib import Path
import sys


def evidence(cf, sonatype):
    local = defaultdict(set)
    remote = defaultdict(set)
    for finding in cf["findings"]:
        for asset in finding["cryptographic_assets"]:
            meta = asset["metadata"]
            label = meta.get("algorithmName") or meta.get("algorithmFamily") or meta["assetType"]
            local[finding["file_path"]].add(label)
    for component in sonatype["components"]:
        if component["type"] != "cryptographic-asset":
            continue
        paths = {o["location"] for o in component.get("evidence", {}).get("occurrences", [])}
        paths.update(p["value"] for p in component.get("properties", [])
                     if p["name"] == "sonatype-cbom:identifier")
        for path in paths:
            remote[path].add(component["name"])
    return local, remote


def main(root):
    reports = root / "reports"
    inputs = [json.loads((reports / name).read_text()) for name in ("cf.json", "sonatype.json")]
    scanners = evidence(*inputs)
    writer = csv.writer(sys.stdout, delimiter="\t", lineterminator="\n")
    writer.writerow(["case", "file", "expected", "crypto_finder", "sonatype"])
    with (root / "expected.tsv").open() as stream:
        for case, name, expected in list(csv.reader(stream, delimiter="\t"))[1:]:
            path = f"{case}/{name}"
            if not (root / "inputs" / path).is_file():
                raise FileNotFoundError(path)
            writer.writerow([case, name, expected, *[
                ", ".join(sorted(scanner[path])) or "-" for scanner in scanners
            ]])


if __name__ == "__main__":
    main(Path(sys.argv[1]))
