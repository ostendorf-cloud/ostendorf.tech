# SPDX-License-Identifier: Apache-2.0
"""Tests of the check of the messages of the web app."""

import json
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

import check_web_i18n  # noqa: E402

SCRIPT = "<script setup>t('a')</script>"


def write(path: Path, text: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8")


class Messages(unittest.TestCase):
    def run_check(self, de: dict, en: dict, components: dict[str, str]) -> list[str]:
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            write(root / "locales" / "de.json", json.dumps(de))
            write(root / "locales" / "en.json", json.dumps(en))
            for name, text in components.items():
                write(root / "app" / name, text)
            return check_web_i18n.check(root / "locales", root / "app")

    def test_a_complete_set_passes(self):
        messages = {"a": {"b": "x"}}
        findings = self.run_check(
            messages,
            messages,
            {"A.vue": "<script setup>t('a.b')</script><template><p>{{ t('a.b') }}</p></template>"},
        )
        self.assertEqual(findings, [])

    def test_a_key_missing_in_one_locale(self):
        findings = self.run_check(
            {"a": "x", "b": "y"},
            {"a": "x"},
            {"A.vue": "<script setup>t('a'); t('b')</script><template></template>"},
        )
        self.assertEqual(findings, ["en.json: missing key b"])

    def test_an_unused_key(self):
        findings = self.run_check(
            {"a": "x", "b": "y"},
            {"a": "x", "b": "y"},
            {"A.vue": "<script setup>t('a')</script><template></template>"},
        )
        self.assertEqual(findings, ["unused key b"])

    def test_a_dynamic_key_marks_what_it_fits(self):
        messages = {"c": {"one": {"label": "1"}, "two": {"label": "2"}}}
        findings = self.run_check(
            messages,
            messages,
            {"A.vue": "<script setup>t(`c.${key}.label`)</script><template></template>"},
        )
        self.assertEqual(findings, [])

    def test_a_branch_marks_its_leaves(self):
        messages = {"list": {"first": "1", "second": "2"}}
        findings = self.run_check(
            messages, messages, {"A.vue": "<script setup>tm('list')</script><template></template>"}
        )
        self.assertEqual(findings, [])

    def test_a_key_that_no_file_has(self):
        findings = self.run_check(
            {"a": "x"},
            {"a": "x"},
            {"A.vue": "<script setup>t('a'); t('nope')</script><template></template>"},
        )
        self.assertEqual(len(findings), 1)
        self.assertIn("key not in any locale", findings[0])

    def test_a_fixed_text_in_a_template(self):
        findings = self.run_check(
            {"a": "x"},
            {"a": "x"},
            {"A.vue": "<script setup>t('a')</script><template><p>Hello there</p></template>"},
        )
        self.assertEqual(len(findings), 1)
        self.assertIn("fixed text 'Hello there'", findings[0])

    def test_a_fixed_attribute(self):
        findings = self.run_check(
            {"a": "x"},
            {"a": "x"},
            {"A.vue": SCRIPT + "<template><a aria-label=\"Open menu\">{{ t('a') }}</a></template>"},
        )
        self.assertEqual(len(findings), 1)
        self.assertIn("aria-label", findings[0])

    def test_a_bound_attribute_and_a_separator_pass(self):
        findings = self.run_check(
            {"a": "x"},
            {"a": "x"},
            {"A.vue": SCRIPT + "<template><a :aria-label=\"t('a')\">|</a></template>"},
        )
        self.assertEqual(findings, [])

    def test_the_legal_text_is_exempt(self):
        findings = self.run_check(
            {"a": "x"},
            {"a": "x"},
            {
                "A.vue": "<script setup>t('a')</script><template></template>",
                "TermsDe.vue": "<template><p>Geltungsbereich</p></template>",
            },
        )
        self.assertEqual(findings, [])


class RealMessages(unittest.TestCase):
    def test_the_messages_of_the_app_pass(self):
        self.assertEqual(check_web_i18n.check(), [])


if __name__ == "__main__":
    unittest.main()
