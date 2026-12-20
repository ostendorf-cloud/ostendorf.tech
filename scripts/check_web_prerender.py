"""Checks the prerendered site in the build output of `nuxt generate`.

Usage: check_web_prerender.py <output directory>, for example web/.output/public.

The four indexable pages (de and en, home and terms) must hold their content in the HTML and
have: one h1, a title and a description that no other page has, an absolute canonical link with
the trailing slash, and absolute alternates for both languages plus x-default. The pages of the
old address /agb must refresh to the terms page of their language and be noindex. The files 404.html
and the start page must exist, the sitemaps must list exactly the four indexable pages and
robots.txt must link the sitemap index.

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
LOCALES = ("de", "en")
PAGES = ("", "terms")

# A text that only the content of the page has, to see that the content is in the HTML.
MARKERS = {
    ("de", ""): ('id="services"', 'id="contact"', "Leistungen"),
    ("en", ""): ('id="services"', 'id="contact"', "Services"),
    ("de", "terms"): ("Geltungsbereich",),
    ("en", "terms"): ("Scope of application",),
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
    if not head.lang.startswith(locale):
        findings.append(f"{name}: html lang is {head.lang!r}")
    own = f"{ORIGIN}/{name}"
    canonical = head.link_hrefs("canonical").get("")
    if canonical != own:
        findings.append(f"{name}: canonical is {canonical!r}, needs {own!r}")
    alternates = head.link_hrefs("alternate")
    for code in (*LOCALES, "x-default"):
        expected = f"{ORIGIN}/{'de' if code == 'x-default' else code}/{page + '/' if page else ''}"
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


def check_moved(root: Path, locale: str) -> list[str]:
    path = root / locale / "agb" / "index.html"
    if not path.is_file():
        return [f"{locale}/agb/: the redirect page is missing"]
    head, _ = parse(path)
    findings = []
    refresh = head.meta_content(**{"http-equiv": "refresh"}) or ""
    if not re.search(rf"url=/{locale}/terms/$", refresh):
        findings.append(
            f"{locale}/agb/: refresh is {refresh!r}, needs a refresh to /{locale}/terms/"
        )
    if "noindex" not in (head.meta_content(name="robots") or ""):
        findings.append(f"{locale}/agb/: the page is not noindex")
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
        findings += check_moved(root, locale)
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
