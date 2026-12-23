# SPDX-License-Identifier: Apache-2.0
"""Tests of the contrast check of the tokens."""

import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

import check_web_contrast  # noqa: E402

CSS = """
:root {
  --foreground: #000000;
  --background: #ffffff;
}

.dark {
  --foreground: #ffffff;
  --background: #000000;
}
"""


class Ratio(unittest.TestCase):
    def test_black_on_white_is_21(self):
        self.assertAlmostEqual(check_web_contrast.ratio("#000000", "#ffffff"), 21.0)

    def test_same_color_is_1(self):
        self.assertAlmostEqual(check_web_contrast.ratio("#777777", "#777777"), 1.0)

    def test_order_does_not_matter(self):
        a = check_web_contrast.ratio("#6a2bdc", "#f6f5fd")
        b = check_web_contrast.ratio("#f6f5fd", "#6a2bdc")
        self.assertAlmostEqual(a, b)


class Tokens(unittest.TestCase):
    def test_reads_both_blocks(self):
        light = check_web_contrast.parse_block(CSS, ":root")
        dark = check_web_contrast.parse_block(CSS, ".dark")
        self.assertEqual(light["foreground"], "#000000")
        self.assertEqual(dark["foreground"], "#ffffff")

    def test_a_missing_rule_is_an_error(self):
        with self.assertRaises(ValueError):
            check_web_contrast.parse_block(CSS, ".missing")

    def test_a_missing_token_is_an_error(self):
        with self.assertRaises(ValueError):
            check_web_contrast.measure(CSS)


class RealTokens(unittest.TestCase):
    def test_every_pair_of_app_css_passes(self):
        rows = check_web_contrast.measure(check_web_contrast.CSS.read_text(encoding="utf-8"))
        self.assertEqual([row for row in rows if row[3] < row[4]], [])


if __name__ == "__main__":
    unittest.main()
