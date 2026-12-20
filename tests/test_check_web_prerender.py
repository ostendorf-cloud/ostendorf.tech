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


def moved(target: str) -> str:
    return (
        '<!DOCTYPE html><html><head><meta name="robots" content="noindex">'
        f'<meta http-equiv="refresh" content="0; url={target}">'
        '<script src="/moved.js"></script></head></html>'
    )


def legal(setting: str) -> str:
    return (
        f'<!DOCTYPE html><html data-setting="{setting}"><head>'
        '<meta name="robots" content="noindex">'
        '<script src="/legal-redirect.js"></script></head></html>'
    )


def build(root: Path) -> None:
    markers = {
        ("de-DE", ""): 'id="services" id="contact" Leistungen',
        ("en-US", ""): 'id="services" id="contact" Services',
        ("de-DE", "terms"): "Geltungsbereich",
        ("en-US", "terms"): "Scope of application",
    }
    urls = []
    for (locale, name), marker in markers.items():
        path = f"{name}/" if name else ""
        target = root / locale / name / "index.html" if name else root / locale / "index.html"
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(page(locale, path, marker), encoding="utf-8")
        urls.append(f"{ORIGIN}/{locale}/{path}")
    for old, target in check.MOVED.items():
        (root / old).mkdir(parents=True, exist_ok=True)
        (root / old / "index.html").write_text(moved(target), encoding="utf-8")
    for old, setting in check.LEGAL.items():
        (root / old).mkdir(parents=True)
        (root / old / "index.html").write_text(legal(setting), encoding="utf-8")
    (root / "404.html").write_text("<html></html>", encoding="utf-8")
    (root / "index.html").write_text("<html></html>", encoding="utf-8")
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

    def test_a_missing_old_page(self):
        (self.root / "de" / "agb" / "index.html").unlink()
        self.assertIn("de/agb/: the redirect page is missing", check.check(self.root))

    def test_a_refresh_to_a_wrong_target(self):
        path = self.root / "en" / "agb" / "index.html"
        path.write_text(moved("/en-US/"), encoding="utf-8")
        self.assertTrue(any("en/agb/: refresh is" in f for f in check.check(self.root)))

    def test_a_refresh_page_without_noindex(self):
        path = self.root / "terms" / "index.html"
        path.write_text(path.read_text().replace('content="noindex"', 'content="all"'))
        self.assertIn("terms/: the page is not noindex", check.check(self.root))

    def test_a_refresh_page_without_the_script(self):
        path = self.root / "de" / "index.html"
        path.write_text(path.read_text().replace("/moved.js", "/other.js"))
        self.assertIn("de/: the page does not load /moved.js", check.check(self.root))

    def test_a_missing_legal_page(self):
        (self.root / "imprint" / "index.html").unlink()
        self.assertIn("imprint/: the legal page is missing", check.check(self.root))

    def test_a_legal_page_without_its_setting(self):
        path = self.root / "privacy" / "index.html"
        path.write_text(path.read_text().replace(' data-setting="privacy_url"', ""))
        findings = check.check(self.root)
        self.assertTrue(any("privacy/: data-setting is ''" in f for f in findings))

    def test_a_legal_page_without_the_script(self):
        path = self.root / "privacy" / "index.html"
        path.write_text(path.read_text().replace("/legal-redirect.js", "/x.js"))
        self.assertIn("privacy/: the page does not load /legal-redirect.js", check.check(self.root))

    def test_a_missing_404_page(self):
        (self.root / "404.html").unlink()
        self.assertIn("404.html is missing", check.check(self.root))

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
