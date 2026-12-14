import unittest

try:
    from scripts.check_structure import violations
except ImportError:
    from check_structure import violations


class ViolationsTest(unittest.TestCase):
    def test_violations(self):
        paths = ["x.png", "X.PNG", "sub/dir/y.png", "assets/logo.png",
                 "lib/dashboard/assets/favicon.png",
                 "docs/plans/a.json", "docs/plans/archive/r.json",
                 "docs/plans/B.JSON",
                 ".playwright-mcp/b.yml", "docs/plans/p.md"]
        assert violations(paths) == ["png outside assets: x.png",
                                     "png outside assets: X.PNG",
                                     "png outside assets: sub/dir/y.png",
                                     "plans json: docs/plans/a.json",
                                     "plans json: docs/plans/B.JSON",
                                     "playwright tracked: .playwright-mcp/b.yml"]


if __name__ == "__main__":
    unittest.main()
