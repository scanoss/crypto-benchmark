import tempfile
import unittest
from pathlib import Path

from audit import HERE, audit, component, norm


class JavaPythonAudit(unittest.TestCase):
    def test_names(self):
        self.assertEqual(norm("Typing_Extensions@4.0"), "typing-extensions@4.0")
        self.assertEqual(norm("io.a:B_c@1"), "io.a:B_c@1")
        self.assertEqual(component("pkg:maven/io.a/b@1?type=jar"), "pkg:golang/io.a:b@1")
        self.assertEqual(component("pkg:pypi/A.b@1"), "pkg:golang/a-b@1")

    def test_replay(self):
        with tempfile.TemporaryDirectory() as folder:
            audit(None, Path(folder))
            for name in ("modules.tsv", "sites.tsv", "summary.tsv"):
                self.assertEqual((Path(folder) / name).read_bytes(), (HERE / name).read_bytes())


if __name__ == "__main__":
    unittest.main()
