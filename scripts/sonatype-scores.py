"""Write public source counts from separate cbench score JSON files."""
import csv
import json
import sys
from pathlib import Path

import yaml


def rows(root, entries):
    for suite in ("A", "C"):
        expected = {e["id"] for e in entries if e["suite"] == suite
                    and not e["id"].endswith("-pool")}
        for mode in ("default", "tests"):
            for tool in ("crypto-finder", "sonatype-cbom"):
                path = root / suite / mode / tool / "score.json"
                score = json.loads(path.read_text())
                if (score["tool"] != tool or set(score["scored"]) != expected
                        or len(score["scored"]) != len(expected)):
                    raise ValueError(f"Unexpected tool or entry set in {path}")
                groups = score["by_language"]
                for key in ("tp", "fp", "fn", "duplicates"):
                    if sum(g[key] for g in groups) != score["overall"][key]:
                        raise ValueError(f"Inconsistent {key} in {path}")
                for group in [score["overall"], *groups]:
                    language = "all" if group is score["overall"] else group["group"]
                    yield (suite, mode, tool, language, group["tp"], group["fp"], group["fn"], group["duplicates"])


if __name__ == "__main__":
    manifest = yaml.safe_load(Path("corpus/manifest.yaml").read_text())
    records = list(rows(Path(sys.argv[1]), manifest["entries"]))
    writer = csv.writer(sys.stdout, lineterminator="\n")
    writer.writerow("suite mode tool language tp fp fn duplicates".split())
    writer.writerows(records)
