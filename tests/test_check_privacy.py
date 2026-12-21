"""Tests of the privacy report check: parser, schema, origins, stored keys and the exit codes."""

import contextlib
import io
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

import check_privacy  # noqa: E402

GOOD = """\
# a comment
hosting:
  provider: Own hardware
  country: DE
logs:
  fields: [time, path]
  retention_days: 30
forms: []
third_parties:
  - name: Example Maps
    purpose: Map # trailing comment
    data: [ip_address]
    country: US
    legal_basis: consent
    origin: https://maps.example
  - name: Example Proxy
    purpose: Limit challenges (10 per 20 seconds): proxy
    data: [ip_address]
    country: US
    legal_basis: legitimate_interest
storage:
  - key: theme
    purpose: Remember the color mode
    duration: 1 year
    necessary: true
"""

MANIFEST = "csp:\n  style_attributes: true\n"


def parsed(text: str = GOOD) -> dict:
    return check_privacy.parse(text)


class ParseTest(unittest.TestCase):
    def test_the_example_parses_into_maps_lists_and_scalars(self) -> None:
        data = parsed()
        self.assertEqual(data["hosting"], {"provider": "Own hardware", "country": "DE"})
        self.assertEqual(data["logs"], {"fields": ["time", "path"], "retention_days": 30})
        self.assertEqual(data["forms"], [])
        self.assertEqual(data["storage"][0]["necessary"], True)

    def test_a_list_of_maps_takes_the_first_pair_from_the_dash_line(self) -> None:
        third = parsed()["third_parties"]
        self.assertEqual(len(third), 2)
        self.assertEqual(third[0]["name"], "Example Maps")
        self.assertEqual(third[0]["origin"], "https://maps.example")
        self.assertEqual(third[1]["name"], "Example Proxy")

    def test_a_value_with_a_colon_and_parentheses_is_text(self) -> None:
        third = parsed()["third_parties"]
        self.assertEqual(third[1]["purpose"], "Limit challenges (10 per 20 seconds): proxy")

    def test_flow_lists_and_the_empty_list(self) -> None:
        data = parsed("a: [x, y]\nb: []\n")
        self.assertEqual(data, {"a": ["x", "y"], "b": []})

    def test_scalars_are_quoted_text_booleans_and_integers(self) -> None:
        data = parsed("a: \"q: 1\"\nb: 'single'\nc: true\nd: false\ne: 30\nf: -2\ng: 1.5\n")
        self.assertEqual(
            data, {"a": "q: 1", "b": "single", "c": True, "d": False, "e": 30, "f": -2, "g": "1.5"}
        )

    def test_comments_are_dropped_on_their_own_line_and_after_a_value(self) -> None:
        data = parsed("# top\na: 1 # after\n  # indented\nb: 2\n")
        self.assertEqual(data, {"a": 1, "b": 2})

    def test_a_hash_inside_quotes_is_text(self) -> None:
        self.assertEqual(parsed('a: "x # y"\n')["a"], "x # y")

    def test_a_list_of_scalars_parses(self) -> None:
        data = parsed("csp:\n  connect:\n    - https://a.example\n    - https://b.example\n")
        self.assertEqual(data["csp"], {"connect": ["https://a.example", "https://b.example"]})

    def test_data_and_blob_are_list_items(self) -> None:
        data = parsed("csp:\n  img:\n    - data:\n    - blob:\n    - https://a.example\n")
        self.assertEqual(data["csp"], {"img": ["data:", "blob:", "https://a.example"]})

    def test_a_line_that_is_not_a_pair_is_an_error(self) -> None:
        with self.assertRaises(check_privacy.YamlError):
            parsed("just text\n")

    def test_a_wrong_indent_is_an_error(self) -> None:
        with self.assertRaises(check_privacy.YamlError):
            parsed("a: 1\n    b: 2\n")

    def test_the_real_files_parse(self) -> None:
        check_privacy.load(check_privacy.PRIVACY)
        check_privacy.load(check_privacy.MANIFEST)


class SchemaTest(unittest.TestCase):
    def test_a_good_file_has_no_problem(self) -> None:
        self.assertEqual(check_privacy.schema_problems(parsed()), [])

    def test_a_missing_top_level_section_is_found(self) -> None:
        data = parsed(GOOD.replace("forms: []\n", ""))
        problems = check_privacy.schema_problems(data)
        self.assertEqual(len(problems), 1)
        self.assertIn("`forms` is missing", problems[0])

    def test_a_missing_hosting_key_is_found(self) -> None:
        data = parsed(GOOD.replace("  country: DE\n", ""))
        problems = check_privacy.schema_problems(data)
        self.assertEqual(problems, ["privacy.yaml: `hosting.country` is missing"])

    def test_a_missing_logs_key_is_found(self) -> None:
        data = parsed(GOOD.replace("  retention_days: 30\n", ""))
        problems = check_privacy.schema_problems(data)
        self.assertEqual(problems, ["privacy.yaml: `logs.retention_days` is missing"])

    def test_a_missing_key_of_an_entry_is_found(self) -> None:
        data = parsed(GOOD.replace("    necessary: true\n", ""))
        problems = check_privacy.schema_problems(data)
        self.assertEqual(problems, ["privacy.yaml: `storage` entry 1 has no `necessary`"])

    def test_a_section_that_is_not_a_list_is_found(self) -> None:
        data = parsed(GOOD.replace("forms: []\n", "forms: none\n"))
        problems = check_privacy.schema_problems(data)
        self.assertEqual(len(problems), 1)
        self.assertIn("`forms` is missing", problems[0])

    def test_an_entry_that_is_not_a_map_is_found(self) -> None:
        data = parsed(GOOD.replace("forms: []\n", "forms:\n  - text\n"))
        problems = check_privacy.schema_problems(data)
        self.assertEqual(problems, ["privacy.yaml: `forms` entry 1 is not a map"])

    def test_an_empty_list_is_accepted(self) -> None:
        data = parsed(GOOD.replace("storage:", "x:"))
        data["storage"] = []
        self.assertEqual(check_privacy.schema_problems(data), [])

    def test_a_third_party_needs_no_origin(self) -> None:
        self.assertNotIn("origin", check_privacy.ITEM_SCHEMA["third_parties"])
        self.assertEqual(check_privacy.schema_problems(parsed()), [])


class OriginTest(unittest.TestCase):
    def test_the_origins_of_connect_and_img_are_read(self) -> None:
        manifest = parsed(
            "csp:\n  connect:\n    - https://api.example\n  img:\n    - https://img.example\n"
        )
        self.assertEqual(
            check_privacy.csp_origins(manifest), ["https://api.example", "https://img.example"]
        )

    def test_data_blob_and_self_are_ignored(self) -> None:
        manifest = parsed(
            "csp:\n  connect:\n    - \"'self'\"\n  img:\n    - data:\n    - blob:\n"
            "    - https://img.example\n"
        )
        self.assertEqual(check_privacy.csp_origins(manifest), ["https://img.example"])

    def test_a_policy_without_connect_and_img_has_no_origin(self) -> None:
        self.assertEqual(check_privacy.csp_origins(parsed(MANIFEST)), [])
        data = parsed(GOOD.replace("    origin: https://maps.example\n", ""))
        self.assertEqual(check_privacy.origin_problems(data, []), [])

    def test_a_manifest_without_a_policy_has_no_origin(self) -> None:
        self.assertEqual(check_privacy.csp_origins(parsed("a: 1\n")), [])

    def test_an_origin_without_an_entry_is_found(self) -> None:
        problems = check_privacy.origin_problems(
            parsed(), ["https://maps.example", "https://other.example"]
        )
        self.assertEqual(len(problems), 1)
        self.assertIn("https://other.example", problems[0])
        self.assertIn("build/web/static-server.yaml", problems[0])
        self.assertIn("name it in `origin`", problems[0])

    def test_an_origin_in_img_without_an_entry_is_found(self) -> None:
        manifest = parsed("csp:\n  img:\n    - https://img.example\n")
        problems = check_privacy.origin_problems(parsed(), check_privacy.csp_origins(manifest))
        self.assertEqual(
            problems,
            [
                "build/web/static-server.yaml: the origin https://img.example is in the content "
                "security policy and has no entry in `third_parties` (name it in `origin`)",
                "privacy.yaml: `third_parties` names https://maps.example, "
                "which the policy does not allow",
            ],
        )

    def test_an_entry_for_an_origin_the_policy_has_is_fine(self) -> None:
        self.assertEqual(check_privacy.origin_problems(parsed(), ["https://maps.example"]), [])

    def test_an_entry_whose_origin_the_policy_does_not_allow_is_found(self) -> None:
        problems = check_privacy.origin_problems(parsed(), [])
        self.assertEqual(len(problems), 1)
        self.assertIn("https://maps.example", problems[0])
        self.assertIn("the policy does not allow", problems[0])

    def test_an_entry_without_origin_is_no_problem(self) -> None:
        data = parsed(GOOD.replace("    origin: https://maps.example\n", ""))
        self.assertEqual(check_privacy.origin_problems(data, []), [])

    def test_the_real_policy_has_no_origin(self) -> None:
        manifest = check_privacy.load(check_privacy.MANIFEST)
        self.assertEqual(check_privacy.csp_origins(manifest), [])


class PatternTest(unittest.TestCase):
    def keys(self, code: str) -> set[str]:
        found: set[str] = set()
        for pattern in (
            check_privacy.STORAGE_CALL,
            check_privacy.STORAGE_KEY,
            check_privacy.COOKIE,
            check_privacy.COOKIE_KEY,
            check_privacy.DOCUMENT_COOKIE,
        ):
            found |= set(pattern.findall(code))
        return found

    def test_a_local_storage_call_is_found(self) -> None:
        self.assertEqual(self.keys("window.localStorage.setItem('a-key', v)"), {"a-key"})
        self.assertEqual(self.keys('sessionStorage.getItem("e-key")'), {"e-key"})

    def test_a_storage_key_option_is_found(self) -> None:
        self.assertEqual(self.keys("colorMode: { storageKey: 'ui-color-mode' }"), {"ui-color-mode"})

    def test_a_cookie_key_option_is_found(self) -> None:
        self.assertEqual(
            self.keys("detectBrowserLanguage: { cookieKey: 'site-locale' }"), {"site-locale"}
        )

    def test_use_cookie_is_found(self) -> None:
        self.assertEqual(self.keys("const c = useCookie('c-key')"), {"c-key"})

    def test_use_cookie_as_a_flag_is_not_a_key(self) -> None:
        self.assertEqual(self.keys("detectBrowserLanguage: { useCookie: true }"), set())

    def test_a_document_cookie_write_is_found(self) -> None:
        self.assertEqual(self.keys("document.cookie = `d-key=1`"), {"d-key"})
        self.assertEqual(self.keys("document.cookie = 'd-key=1; path=/'"), {"d-key"})

    def test_reading_the_document_cookie_is_not_a_write(self) -> None:
        code = "const m = document.cookie.match(/(?:^|; )site-locale=([^;]*)/)"
        self.assertEqual(self.keys(code), set())


class StorageTest(unittest.TestCase):
    def test_a_stored_key_without_an_entry_is_found(self) -> None:
        problems = check_privacy.storage_problems(parsed(), {"theme": "a.ts", "other": "b.ts"})
        self.assertEqual(len(problems), 1)
        self.assertIn("b.ts", problems[0])
        self.assertIn("'other'", problems[0])

    def test_an_entry_without_code_is_found(self) -> None:
        problems = check_privacy.storage_problems(parsed(), {})
        self.assertEqual(len(problems), 1)
        self.assertIn("'theme'", problems[0])

    def test_matching_keys_have_no_problem(self) -> None:
        self.assertEqual(check_privacy.storage_problems(parsed(), {"theme": "a.ts"}), [])


class SourceFilesTest(unittest.TestCase):
    def scan(self, files: dict[str, str]) -> dict[str, str]:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            site = root / "web"
            for name, content in files.items():
                path = site / name
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text(content, encoding="utf-8")
            with (
                mock.patch.object(check_privacy, "ROOT", root),
                mock.patch.object(check_privacy, "SITE", site),
            ):
                return check_privacy.written_keys(check_privacy.source_files())

    def test_the_code_of_the_site_is_read(self) -> None:
        found = self.scan(
            {
                "nuxt.config.ts": "storageKey: 'a-key'\ncookieKey: 'b-key'\n",
                "app/app.vue": "<script setup>useCookie('c-key')</script>",
                "public/x.js": "document.cookie = 'd-key=1'",
            }
        )
        self.assertEqual(set(found), {"a-key", "b-key", "c-key", "d-key"})
        self.assertEqual(found["a-key"], str(Path("web") / "nuxt.config.ts"))

    def test_other_files_are_not_read(self) -> None:
        self.assertEqual(self.scan({"notes.md": "localStorage.setItem('a-key', 1)"}), {})

    def test_skipped_directories_are_not_read(self) -> None:
        code = "localStorage.setItem('a-key', 1)"
        for part in ("node_modules", ".nuxt", ".output", "tests", "e2e", "scripts"):
            with self.subTest(part=part):
                self.assertEqual(self.scan({f"{part}/x.ts": code}), {})

    def test_the_keys_of_the_site_are_the_two_it_lists(self) -> None:
        found = check_privacy.written_keys(check_privacy.source_files())
        self.assertEqual(set(found), {"ui-color-mode", "site-locale"})


class MainTest(unittest.TestCase):
    def run_main(self, privacy: str, manifest: str, files: dict[str, str]) -> tuple[int, str, str]:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "privacy.yaml").write_text(privacy, encoding="utf-8")
            (root / "static-server.yaml").write_text(manifest, encoding="utf-8")
            for name, content in files.items():
                path = root / "web" / name
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text(content, encoding="utf-8")
            out, err = io.StringIO(), io.StringIO()
            with (
                mock.patch.object(check_privacy, "ROOT", root),
                mock.patch.object(check_privacy, "PRIVACY", root / "privacy.yaml"),
                mock.patch.object(check_privacy, "MANIFEST", root / "static-server.yaml"),
                mock.patch.object(check_privacy, "SITE", root / "web"),
                contextlib.redirect_stdout(out),
                contextlib.redirect_stderr(err),
            ):
                code = check_privacy.main()
            return code, out.getvalue(), err.getvalue()

    def test_a_matching_site_exits_0_with_the_success_line(self) -> None:
        privacy = GOOD.replace("    origin: https://maps.example\n", "")
        files = {"nuxt.config.ts": "storageKey: 'theme'"}
        code, out, err = self.run_main(privacy, MANIFEST, files)
        self.assertEqual((code, err), (0, ""))
        self.assertIn("privacy.yaml matches", out)

    def test_problems_exit_1_and_go_to_stderr(self) -> None:
        code, out, err = self.run_main(GOOD, MANIFEST, {"nuxt.config.ts": "cookieKey: 'other'"})
        self.assertEqual(code, 1)
        self.assertEqual(out, "")
        self.assertIn("check_privacy:", err)
        self.assertIn("web", err)
        self.assertIn("'other'", err)
        self.assertIn("'theme'", err)

    def test_a_file_that_does_not_parse_exits_1(self) -> None:
        code, _, err = self.run_main("just text\n", MANIFEST, {})
        self.assertEqual(code, 1)
        self.assertIn("privacy.yaml", err)

    def test_a_missing_file_exits_1(self) -> None:
        err = io.StringIO()
        with (
            mock.patch.object(check_privacy, "PRIVACY", Path("/nonexistent/privacy.yaml")),
            contextlib.redirect_stderr(err),
        ):
            self.assertEqual(check_privacy.main(), 1)
        self.assertIn("privacy.yaml", err.getvalue())


class RealFilesTest(unittest.TestCase):
    def test_the_repository_passes(self) -> None:
        self.assertEqual(check_privacy.problems(), [])


if __name__ == "__main__":
    unittest.main()
