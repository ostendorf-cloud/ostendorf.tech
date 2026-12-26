# SPDX-License-Identifier: Apache-2.0
"""Checks the messages of the web app.

- Every locale file has the same keys.
- Every message key used in the code exists, and every key in a file is used.
- No visible text is fixed in a template: a text node or a text attribute without a key.

A key is used when the code names it in a call of `t`, `te`, `tm` or `rt`, or names the start of
it: a call with a template literal such as `home.contact.channels.${key}.label` marks every key
that fits the pattern. A call with the name of a branch (`home.about.paragraphs`) marks the
branch.

Components in EXEMPT_COMPONENTS hold text that is not split into keys, with the reason.

Exit 0 when fine, 1 on a finding.
"""

from __future__ import annotations

import json
import re
import sys
from collections.abc import Iterator
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
APP = ROOT / "web" / "app"
LOCALES = ROOT / "web" / "i18n" / "locales"

# Legal text is not split into keys: the general terms are carried over as they are on the old site,
# one file per language, and the own sections of the privacy policy hold both languages in one file,
# like the shared blocks of the ui library.
EXEMPT_COMPONENTS = frozenset({"TermsDe.vue", "TermsEn.vue", "PrivacySite.vue"})

CALL = re.compile(r"""(?<![\w.])\$?(?:t|te|tm|rt)\(\s*(['"`])((?:(?!\1).)*)\1""", re.DOTALL)
TEXT_ATTRIBUTES = ("aria-label", "title", "alt", "placeholder", "aria-description")


def flatten(value: object, prefix: str = "") -> Iterator[str]:
    """The leaf keys of a message tree. A list is one leaf."""
    if isinstance(value, dict):
        for key, child in value.items():
            yield from flatten(child, f"{prefix}{key}.")
    else:
        yield prefix.rstrip(".")


def load(path: Path) -> set[str]:
    return set(flatten(json.loads(path.read_text(encoding="utf-8"))))


def used_patterns(root: Path) -> list[re.Pattern[str]]:
    """One pattern per key the code names. A placeholder of a template literal fits any key part."""
    patterns: list[re.Pattern[str]] = []
    for path in sorted(root.rglob("*")):
        if path.suffix not in {".vue", ".ts"} or "node_modules" in path.parts:
            continue
        for match in CALL.finditer(path.read_text(encoding="utf-8")):
            text = match.group(2)
            parts = re.split(r"\$\{[^}]*\}", text)
            body = "[^.]+(?:\\.[^.]+)*".join(re.escape(part) for part in parts)
            # The key itself, or a branch below it.
            patterns.append(re.compile(rf"^{body}(?:\.[^.]+)*$"))
    return patterns


def fixed_texts(path: Path) -> list[str]:
    """Visible text in the template of a component that is not a message."""
    source = path.read_text(encoding="utf-8")
    start = source.find("<template>")
    if start < 0:
        return []
    template = re.sub(r"<!--.*?-->", "", source[start:], flags=re.DOTALL)
    template = re.sub(r"<(script|style|noscript)\b.*?</\1>", "", template, flags=re.DOTALL)
    found: list[str] = []
    for match in re.finditer(r">([^<>]+)<", template):
        text = re.sub(r"\{\{.*?\}\}", "", match.group(1), flags=re.DOTALL).strip()
        if re.search(r"[A-Za-zÄÖÜäöüß]{2,}", text):
            found.append(text)
    for name in TEXT_ATTRIBUTES:
        for match in re.finditer(rf'(?<![:\w-]){name}="([^"]+)"', template):
            if re.search(r"[A-Za-zÄÖÜäöüß]{2,}", match.group(1)):
                found.append(f'{name}="{match.group(1)}"')
    return found


def check(locales: Path = LOCALES, app: Path = APP) -> list[str]:
    findings: list[str] = []
    files = sorted(locales.glob("*.json"))
    keys = {path.stem: load(path) for path in files}
    if not keys:
        return [f"{locales}: no locale file"]
    union = set().union(*keys.values())
    for name, own in keys.items():
        for key in sorted(union - own):
            findings.append(f"{name}.json: missing key {key}")

    patterns = used_patterns(app)
    for key in sorted(union):
        if not any(pattern.match(key) for pattern in patterns):
            findings.append(f"unused key {key}")
    for pattern in patterns:
        if not any(pattern.match(key) for key in union) and not _is_prefix_of_any(pattern, union):
            findings.append(f"key not in any locale: {pattern.pattern}")

    for path in sorted(app.rglob("*.vue")):
        if path.name in EXEMPT_COMPONENTS:
            continue
        for text in fixed_texts(path):
            findings.append(f"{path.relative_to(app)}: fixed text {text!r}")
    return findings


def _is_prefix_of_any(pattern: re.Pattern[str], keys: set[str]) -> bool:
    return any(pattern.match(key) for key in keys)


def main() -> int:
    findings = check()
    for finding in findings:
        print(finding)
    if findings:
        print(f"{len(findings)} finding(s) in the messages of the web app.")
        return 1
    print("The messages of the web app are complete, used and not fixed in templates.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
