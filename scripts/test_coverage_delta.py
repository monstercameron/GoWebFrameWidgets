import unittest

from coverage_delta import changed_lines, summarize


class CoverageDeltaTest(unittest.TestCase):
    def test_counts_changed_executable_lines_and_ignores_uncovered_new_lines(self):
        diff = """diff --git a/kit/button.go b/kit/button.go
--- a/kit/button.go
+++ b/kit/button.go
@@ -4,0 +5,3 @@
+first()
+second()
+third()
"""
        profile = """mode: atomic
github.com/monstercameron/GoWebFrameWidgets/kit/button.go:5.1,7.2 3 1
github.com/monstercameron/GoWebFrameWidgets/kit/button.go:8.1,9.2 1 0
"""
        changed = changed_lines(diff)
        hits, total, _, _ = summarize(profile, changed)
        self.assertEqual((hits, total), (3, 3))

    def test_reports_no_executable_changed_lines(self):
        hits, total, _, _ = summarize("mode: atomic\n", {"kit/button.go": {10}})
        self.assertEqual((hits, total), (0, 0))


if __name__ == "__main__":
    unittest.main()
