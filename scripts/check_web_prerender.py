"""Checks the prerendered site in the build output of `nuxt generate`.

Usage: check_web_prerender.py <output directory>, for example web/.output/public.

The four indexable pages (de-DE and en-US, home and terms) must hold their content in the HTML
and have: one h1, a title and a description that no other page has, an absolute canonical link
with the trailing slash, and absolute alternates for both languages plus x-default (de-DE).
The seven pages of the old addresses (MOVED) must refresh to their target, load /moved.js and
be noindex. The pages /imprint/ and /privacy/ must be noindex, name their setting and load
/legal-redirect.js. The files 404.html and the start page must exist, the sitemaps must list
exactly the four indexable pages and robots.txt must link the sitemap index.

The link checker runs inside `nuxt generate` with failOnError, so a build that reaches this check
has passed it.

Exit 0 when fine, 1 on a finding, 2 on a usage error.
"""

from __future__ import annotations

import re
import sys
from html.parser import HTMLParser
from pathlib import Path

ORIGIN = "https://ostendorf.tech"
LOCALES = ("de-DE", "en-US")
DEFAULT_LOCALE = "de-DE"
PAGES = ("", "terms")

# A text that only the content of the page has, to see that the content is in the HTML.
MARKERS = {
    ("de-DE", ""): ('id="services"', 'id="contact"', "Leistungen"),
    ("en-US", ""): ('id="services"', 'id="contact"', "Services"),
    ("de-DE", "terms"): ("Geltungsbereich",),
    ("en-US", "terms"): ("Scope of application",),
}


class Head(HTMLParser):
    def __init__(self) -> None:
        super().__init__(convert_charrefs=True)
        self.title = ""
        self.in_title = False
        self.h1 = 0
        self.meta: list[dict[str, str]] = []
        self.links: list[dict[str, str]] = []
        self.lang = ""
        self.data_setting = ""

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        values = {k: v or "" for k, v in attrs}
        if tag == "title":
            self.in_title = True
        elif tag == "h1":
            self.h1 += 1
        elif tag == "meta":
            self.meta.append(values)
        elif tag == "link":
            self.links.append(values)
        elif tag == "html":
            self.lang = values.get("lang", "")
            self.data_setting = values.get("data-setting", "")

    def handle_endtag(self, tag: str) -> None:
        if tag == "title":
            self.in_title = False

    def handle_data(self, data: str) -> None:
        if self.in_title:
            self.title += data

    def meta_content(self, **match: str) -> str | None:
        for entry in self.meta:
            if all(entry.get(k) == v for k, v in match.items()):
                return entry.get("content")
        return None

    def link_hrefs(self, rel: str) -> dict[str, str]:
        found: dict[str, str] = {}
        for entry in self.links:
            if entry.get("rel") == rel:
                found[entry.get("hreflang", "")] = entry.get("href", "")
        return found


def parse(path: Path) -> tuple[Head, str]:
    text = path.read_text(encoding="utf-8")
    head = Head()
    head.feed(text)
    return head, text


def check_page(root: Path, locale: str, page: str, seen: dict[str, dict[str, str]]) -> list[str]:
    name = f"{locale}/{page}/" if page else f"{locale}/"
    path = root / locale / page / "index.html" if page else root / locale / "index.html"
    if not path.is_file():
        return [f"{name}: {path.relative_to(root)} is missing"]
    head, text = parse(path)
    findings: list[str] = []
    for marker in MARKERS[(locale, page)]:
        if marker not in text:
            findings.append(f"{name}: the HTML lacks its content ({marker!r})")
    if head.h1 != 1:
        findings.append(f"{name}: {head.h1} h1 elements, needs exactly one")
    title = head.title.strip()
    description = head.meta_content(name="description") or ""
    if not title:
        findings.append(f"{name}: no title")
    if not description:
        findings.append(f"{name}: no description")
    for kind, value in (("title", title), ("description", description)):
        other = seen.setdefault(kind, {}).get(value)
        if value and other:
            findings.append(f"{name}: the {kind} is the one of {other}")
        seen[kind][value] = name
    if head.lang != locale:
        findings.append(f"{name}: html lang is {head.lang!r}")
    own = f"{ORIGIN}/{name}"
    canonical = head.link_hrefs("canonical").get("")
    if canonical != own:
        findings.append(f"{name}: canonical is {canonical!r}, needs {own!r}")
    alternates = head.link_hrefs("alternate")
    for code in (*LOCALES, "x-default"):
        language = DEFAULT_LOCALE if code == "x-default" else code
        expected = f"{ORIGIN}/{language}/{page + '/' if page else ''}"
        if alternates.get(code) != expected:
            findings.append(
                f"{name}: alternate {code} is {alternates.get(code)!r}, needs {expected!r}"
            )
    if head.meta_content(name="robots", **{}) and "noindex" in (
        head.meta_content(name="robots") or ""
    ):
        findings.append(f"{name}: an indexable page is noindex")
    for prop in ("og:title", "og:description", "og:image"):
        if not head.meta_content(property=prop):
            findings.append(f"{name}: no {prop}")
    image = head.meta_content(property="og:image") or ""
    if image and not image.startswith(ORIGIN + "/"):
        findings.append(f"{name}: og:image is not on the own origin: {image}")
    return findings


# The old addresses and the page they refresh to. static-server has no redirect rules yet.
MOVED = {
    "de": "/de-DE/",
    "en": "/en-US/",
    "de/terms": "/de-DE/terms/",
    "en/terms": "/en-US/terms/",
    "de/agb": "/de-DE/terms/",
    "en/agb": "/en-US/terms/",
    "terms": "/de-DE/terms/",
}

# The old addresses of the legal pages and the setting of /config.json each one goes to.
LEGAL = {"imprint": "imprint_url", "privacy": "privacy_url"}


def check_moved(root: Path, old: str, target: str) -> list[str]:
    name = f"{old}/"
    path = root / old / "index.html"
    if not path.is_file():
        return [f"{name}: the redirect page is missing"]
    head, text = parse(path)
    findings = []
    refresh = head.meta_content(**{"http-equiv": "refresh"}) or ""
    if refresh != f"0; url={target}":
        findings.append(f"{name}: refresh is {refresh!r}, needs '0; url={target}'")
    if "noindex" not in (head.meta_content(name="robots") or ""):
        findings.append(f"{name}: the page is not noindex")
    if 'src="/moved.js"' not in text:
        findings.append(f"{name}: the page does not load /moved.js")
    return findings


def check_legal(root: Path, old: str, setting: str) -> list[str]:
    name = f"{old}/"
    path = root / old / "index.html"
    if not path.is_file():
        return [f"{name}: the legal page is missing"]
    head, text = parse(path)
    findings = []
    if head.data_setting != setting:
        findings.append(f"{name}: data-setting is {head.data_setting!r}, needs {setting!r}")
    if "noindex" not in (head.meta_content(name="robots") or ""):
        findings.append(f"{name}: the page is not noindex")
    if 'src="/legal-redirect.js"' not in text:
        findings.append(f"{name}: the page does not load /legal-redirect.js")
    return findings


def sitemap_urls(root: Path) -> list[str] | str:
    index = root / "sitemap_index.xml"
    if not index.is_file():
        return "sitemap_index.xml is missing"
    urls: list[str] = []
    for loc in re.findall(r"<loc>(.*?)</loc>", index.read_text(encoding="utf-8")):
        if not loc.startswith(ORIGIN + "/"):
            return f"the sitemap {loc} is not on the own origin"
        sub = root / loc.removeprefix(ORIGIN + "/")
        if not sub.is_file():
            return f"the sitemap {loc} is not in the output"
        urls += re.findall(r"<url>\s*<loc>(.*?)</loc>", sub.read_text(encoding="utf-8"))
    return urls


def check(root: Path) -> list[str]:
    findings: list[str] = []
    seen: dict[str, dict[str, str]] = {}
    for locale in LOCALES:
        for page in PAGES:
            findings += check_page(root, locale, page, seen)
    for old, target in MOVED.items():
        findings += check_moved(root, old, target)
    for old, setting in LEGAL.items():
        findings += check_legal(root, old, setting)
    if not (root / "404.html").is_file():
        findings.append("404.html is missing")
    if not (root / "index.html").is_file():
        findings.append("index.html, the start page that sends to a language, is missing")
    urls = sitemap_urls(root)
    expected = sorted(
        f"{ORIGIN}/{locale}/{page + '/' if page else ''}" for locale in LOCALES for page in PAGES
    )
    if isinstance(urls, str):
        findings.append(urls)
    elif sorted(urls) != expected:
        findings.append(f"the sitemaps list {sorted(urls)}, they must list exactly {expected}")
    robots = root / "robots.txt"
    if not robots.is_file() or f"Sitemap: {ORIGIN}/sitemap_index.xml" not in robots.read_text(
        encoding="utf-8"
    ):
        findings.append("robots.txt does not link the sitemap index")
    return findings


def main(argv: list[str]) -> int:
    if len(argv) != 1:
        print(__doc__, file=sys.stderr)
        return 2
    root = Path(argv[0])
    if not root.is_dir():
        print(f"{root} is no directory. Build the site first: task build:web", file=sys.stderr)
        return 2
    findings = check(root)
    for finding in findings:
        print(finding)
    if findings:
        print(f"{len(findings)} finding(s) in the prerendered site.")
        return 1
    print("The prerendered site has its pages, redirects, 404 page and sitemap.")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
