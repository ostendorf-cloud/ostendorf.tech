# SPDX-License-Identifier: Apache-2.0
"""Tests of the check of the prerendered site, on a small site in a temporary directory."""

import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "scripts"))

import check_web_prerender as check  # noqa: E402

ORIGIN = check.ORIGIN


def page(locale: str, path: str, marker: str, title: str = "", description: str = "") -> str:
    own = f"{ORIGIN}/{locale}/{path}"
    suffix = f"{path}"
    return f"""<!DOCTYPE html><html lang="{locale}"><head>
<title>{title or f"Title {locale} {path}"}</title>
<meta name="description" content="{description or f"Description {locale} {path}"}">
<meta property="og:title" content="t"><meta property="og:description" content="d">
<meta property="og:image" content="{ORIGIN}/og-image.png">
<link rel="canonical" href="{own}">
<link rel="alternate" hreflang="de-DE" href="{ORIGIN}/de-DE/{suffix}">
<link rel="alternate" hreflang="en-US" href="{ORIGIN}/en-US/{suffix}">
<link rel="alternate" hreflang="x-default" href="{ORIGIN}/de-DE/{suffix}">
</head><body><h1>Headline</h1><p>{marker}</p></body></html>"""


def build(root: Path) -> None:
    markers = {
        ("de-DE", ""): 'id="services" id="contact" Leistungen',
        ("en-US", ""): 'id="services" id="contact" Services',
        ("de-DE", "terms"): "Geltungsbereich",
        ("en-US", "terms"): "Scope of application",
        ("de-DE", "imprint"): "__ss_operator_street__ Streitbeilegungsverfahren",
        ("en-US", "imprint"): "__ss_operator_street__ dispute resolution proceedings",
        ("de-DE", "privacy"): "__ss_operator_street__ Kontaktformular",
        ("en-US", "privacy"): "__ss_operator_street__ Contact form",
    }
    urls = []
    for (locale, name), marker in markers.items():
        path = f"{name}/" if name else ""
        target = root / locale / name / "index.html" if name else root / locale / "index.html"
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(page(locale, path, marker), encoding="utf-8")
        urls.append(f"{ORIGIN}/{locale}/{path}")
    (root / "404.html").write_text(
        '<h1>Page not found</h1><a href="/de-DE/">Deutsch</a><a href="/en-US/">English</a>',
        encoding="utf-8",
    )
    for name in check.START_PAGES:
        (root / name).parent.mkdir(exist_ok=True)
        (root / name).write_text("<html></html>", encoding="utf-8")
    (root / "index.html").write_text(
        f'<meta property="og:title" content="Title">'
        f'<meta property="og:description" content="Description">'
        f'<meta property="og:image" content="{ORIGIN}/og-image.png">'
        f'<meta property="og:image:alt" content="Logo">',
        encoding="utf-8",
    )
    (root / "og-image.png").touch()
    (root / "robots.txt").write_text(f"Sitemap: {ORIGIN}/sitemap_index.xml\n", encoding="utf-8")
    (root / "__sitemap__").mkdir()
    entries = "".join(f"<url><loc>{url}</loc></url>" for url in urls)
    (root / "__sitemap__" / "all.xml").write_text(f"<urlset>{entries}</urlset>", encoding="utf-8")
    (root / "sitemap_index.xml").write_text(
        f"<sitemapindex><sitemap><loc>{ORIGIN}/__sitemap__/all.xml</loc></sitemap></sitemapindex>",
        encoding="utf-8",
    )


class Site(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.root = Path(self.directory.name)
        build(self.root)

    def tearDown(self):
        self.directory.cleanup()

    def test_a_good_site_passes(self):
        self.assertEqual(check.check(self.root), [])

    def test_a_missing_page(self):
        (self.root / "en-US" / "terms" / "index.html").unlink()
        self.assertIn("en-US/terms/: en-US/terms/index.html is missing", check.check(self.root))

    def test_content_missing_in_the_html(self):
        path = self.root / "de-DE" / "terms" / "index.html"
        path.write_text(path.read_text().replace("Geltungsbereich", ""), encoding="utf-8")
        self.assertTrue(any("lacks its content" in f for f in check.check(self.root)))

    def test_two_h1(self):
        path = self.root / "de-DE" / "index.html"
        path.write_text(path.read_text().replace("<p>", "<h1>Two</h1><p>", 1), encoding="utf-8")
        self.assertTrue(any("2 h1" in f for f in check.check(self.root)))

    def test_a_duplicate_title(self):
        path = self.root / "en-US" / "index.html"
        text = path.read_text().replace("Title en-US ", "Title de-DE ")
        path.write_text(text.replace("Title de-DE /", "Title de-DE "), encoding="utf-8")
        other = self.root / "de-DE" / "index.html"
        other.write_text(
            other.read_text().replace("Title de-DE /", "Title de-DE "), encoding="utf-8"
        )
        self.assertTrue(any("the title is the one of" in f for f in check.check(self.root)))

    def test_a_canonical_without_the_slash(self):
        path = self.root / "de-DE" / "terms" / "index.html"
        path.write_text(
            path.read_text().replace(
                f'rel="canonical" href="{ORIGIN}/de-DE/terms/"',
                f'rel="canonical" href="{ORIGIN}/de-DE/terms"',
            ),
            encoding="utf-8",
        )
        self.assertTrue(any("canonical is" in f for f in check.check(self.root)))

    def test_a_missing_alternate(self):
        path = self.root / "de-DE" / "index.html"
        path.write_text(
            path.read_text().replace('hreflang="x-default"', 'hreflang="fr"'), encoding="utf-8"
        )
        self.assertTrue(any("alternate x-default" in f for f in check.check(self.root)))

    def test_a_missing_404_page(self) -> None:
        (self.root / "404.html").unlink()
        self.assertIn("404.html is missing", check.check(self.root))

    def test_a_404_page_with_only_a_client_shell(self) -> None:
        (self.root / "404.html").write_text('<div id="__nuxt"></div>', encoding="utf-8")
        self.assertIn(
            "404.html needs a heading and links to both home pages", check.check(self.root)
        )

    def test_a_missing_start_page(self):
        (self.root / "privacy" / "index.html").unlink()
        self.assertTrue(any("privacy/index.html" in f for f in check.check(self.root)))

    def test_root_without_a_share_preview(self):
        (self.root / "index.html").write_text("<html></html>", encoding="utf-8")
        self.assertIn("index.html: no og:title", check.check(self.root))

    def test_a_legal_page_without_the_operator_block_or_the_text_of_the_site(self):
        path = self.root / "de-DE" / "privacy" / "index.html"
        for marker in ("__ss_operator_street__", "Kontaktformular"):
            with self.subTest(marker=marker):
                text = path.read_text(encoding="utf-8")
                path.write_text(text.replace(marker, ""), encoding="utf-8")
                self.assertTrue(any(marker in f for f in check.check(self.root)))
                path.write_text(text, encoding="utf-8")

    def test_the_sitemap_lists_exactly_the_indexable_pages(self):
        path = self.root / "__sitemap__" / "all.xml"
        path.write_text(
            path.read_text().replace(
                "</urlset>", f"<url><loc>{ORIGIN}/de-DE/agb/</loc></url></urlset>"
            ),
            encoding="utf-8",
        )
        self.assertTrue(any("must list exactly" in f for f in check.check(self.root)))

    def test_robots_must_link_the_sitemap(self):
        (self.root / "robots.txt").write_text("User-agent: *\n", encoding="utf-8")
        self.assertIn("robots.txt does not link the sitemap index", check.check(self.root))


if __name__ == "__main__":
    unittest.main()
