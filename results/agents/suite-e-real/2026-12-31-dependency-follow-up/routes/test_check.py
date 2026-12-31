import tempfile
import unittest
from pathlib import Path

from check import Source, spellings, verify


class RouteCheck(unittest.TestCase):
    def test_steps(self):
        with tempfile.TemporaryDirectory() as folder:
            work = Path(folder)
            app, lib = work / "real/go-x/app", work / "real/go-x/deps/one.dev/Lib@v1"
            app.mkdir(parents=True), lib.mkdir(parents=True)
            (app / "main.go").write_text("package main\n\nlib.Open()\n")
            (lib / "a.go").write_text("package lib\n")
            source, main = Source(work, "go-x"), {"file": "main.go"}
            step = {"function": "one.dev/lib.Open", "called_at": 3}
            self.assertEqual(verify(source, main, step), "call")
            self.assertEqual(verify(source, main, dict(step, called_at=1)), "not_named")
            self.assertEqual(verify(source, main, dict(step, called_at=9)), "not_named")
            self.assertEqual(verify(source, main, {"function": "one.dev/lib.<module>"}), "import")
            owner = {"component": "pkg:golang/one.dev/lib@v1", "file": "dev/Lib@v1/a.go"}
            self.assertEqual(verify(source, owner, {"function": "x.lib", "called_at": 1}), "call")
            self.assertEqual(verify(source, dict(owner, file="b.go"), step), "no_source")

    def test_spellings(self):
        self.assertEqual(spellings("a/b.*Config.renew"), {"renew"})
        self.assertIn("Key", spellings("org.Outer$Key.<init>"))


if __name__ == "__main__":
    unittest.main()
