import tempfile
import unittest
from pathlib import Path

from analyze import HERE, audit, modules, routes, verdict


class TransitiveAudit(unittest.TestCase):
    def test_build_paths(self):
        rows = [("app", "app", "", "true", "one/api two fmt"),
                ("one/api", "one", "v1", "false", "one/core two"),
                ("one/core", "one", "v1", "false", "three"),
                ("two", "two", "v2", "false", ""),
                ("three", "three", "v3", "false", "")]
        packages = ["one@v1/api", "one@v1/core", "two@v2", "three@v3"]
        paths = routes(modules(rows, packages))
        self.assertEqual(paths["two@v2"], ["app", "two@v2"])
        self.assertEqual(paths["three@v3"], ["app", "one@v1", "three@v3"])
        with self.assertRaises(ValueError):
            modules(rows, packages[:-1])
        with self.assertRaises(ValueError):
            routes({"app": set(), "lib@v1": set()})

    def test_strict_pin_and_chain(self):
        def score(*records):
            return verdict("Lib@v1", "reachable", "correct", records)

        hit = dict(component="pkg:golang/lib@v1", reachability="reachable", call_chain=["api"])
        self.assertEqual(score(hit), ("correct", True))
        self.assertEqual(score(dict(hit, call_chain=[])), ("correct", False))
        self.assertEqual(score(dict(hit, component="pkg:golang/lib@v2")), ("missing", False))
        self.assertEqual(score(dict(hit, reachability="unknown")), ("unknown", False))
        self.assertEqual(score(dict(hit, reachability="unreachable")), ("wrong", False))
        self.assertEqual(score(hit, hit), ("correct", True))

    def test_replay(self):
        with tempfile.TemporaryDirectory() as folder:
            out = Path(folder)
            audit(None, out)
            for name in ("modules.tsv", "sites.tsv", "summary.tsv"):
                self.assertEqual((out / name).read_bytes(), (HERE / name).read_bytes())
