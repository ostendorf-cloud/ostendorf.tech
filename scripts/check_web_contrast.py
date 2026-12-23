# SPDX-License-Identifier: Apache-2.0
"""Computes the contrast of the color pairs of the tokens in web/app/assets/css/app.css.

The skill `theming` asks for 4.5:1 for text and 3:1 for the borders of controls, focus rings and
icons. A hairline separator is decoration and exempt. Each pair is measured in light and in dark
mode. With `--list` the script prints a table of every pair, for a pull request.

Exit 0 when every pair passes, 1 on a finding.
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CSS = ROOT / "web" / "app" / "assets" / "css" / "app.css"

TEXT = 4.5
CONTROL = 3.0

# (foreground token, background token, minimum ratio, what it is)
PAIRS: tuple[tuple[str, str, float, str], ...] = (
    ("foreground", "background", TEXT, "body text"),
    ("foreground", "background-raised", TEXT, "body text on the raised ground"),
    ("card-foreground", "card", TEXT, "text on a card"),
    ("foreground", "card-hover", TEXT, "text on a hovered card"),
    ("foreground", "accent", TEXT, "text on the hover ground of a control"),
    ("muted-foreground", "background", TEXT, "secondary text"),
    ("muted-foreground", "background-raised", TEXT, "secondary text on the raised ground"),
    ("muted-foreground", "card", TEXT, "secondary text on a card"),
    ("brand-text", "background", TEXT, "link and eyebrow text"),
    ("brand-text", "background-raised", TEXT, "link text on the raised ground"),
    ("brand-text", "card", TEXT, "text of the brand on a card"),
    ("brand-text", "brand-subtle", TEXT, "icon and band name on its plate"),
    ("info-text", "card", TEXT, "band link, info"),
    ("info-text", "info-subtle", TEXT, "band name, info"),
    ("success-text", "card", TEXT, "band link and sent state, success"),
    ("success-text", "success-subtle", TEXT, "band name, success"),
    ("danger-text", "card", TEXT, "error text"),
    ("danger-text", "background", TEXT, "error text on the page"),
    ("primary-foreground", "primary", TEXT, "label of the primary button"),
    ("destructive-foreground", "destructive", TEXT, "label of a destructive button"),
    ("input", "background", CONTROL, "border of a control on the page"),
    ("input", "card", CONTROL, "border of a control on a card"),
    ("ring", "background", CONTROL, "focus ring on the page"),
    ("ring", "card", CONTROL, "focus ring on a card"),
    ("brand", "background", CONTROL, "icon of the brand"),
    ("brand", "card", CONTROL, "icon of the brand on a card"),
    ("brand-strong", "card", CONTROL, "end of the gradient border on a card"),
)


def parse_block(css: str, selector: str) -> dict[str, str]:
    """The custom properties of the first rule with exactly this selector."""
    match = re.search(rf"(?m)^{re.escape(selector)}\s*\{{(.*?)^\}}", css, re.DOTALL)
    if not match:
        raise ValueError(f"no rule {selector}")
    return dict(re.findall(r"--([\w-]+):\s*(#[0-9a-fA-F]{6})\s*;", match.group(1)))


def luminance(color: str) -> float:
    channels = [int(color[i : i + 2], 16) / 255 for i in (1, 3, 5)]
    linear = [c / 12.92 if c <= 0.03928 else ((c + 0.055) / 1.055) ** 2.4 for c in channels]
    return 0.2126 * linear[0] + 0.7152 * linear[1] + 0.0722 * linear[2]


def ratio(foreground: str, background: str) -> float:
    a, b = luminance(foreground), luminance(background)
    high, low = max(a, b), min(a, b)
    return (high + 0.05) / (low + 0.05)


def measure(css: str) -> list[tuple[str, str, str, float, float, str]]:
    """Every pair in both modes: mode, foreground, background, ratio, minimum, purpose."""
    light = parse_block(css, ":root")
    dark = {**light, **parse_block(css, ".dark")}
    rows = []
    for mode, tokens in (("light", light), ("dark", dark)):
        for foreground, background, minimum, purpose in PAIRS:
            if foreground not in tokens or background not in tokens:
                raise ValueError(f"{mode}: no token {foreground} or {background}")
            rows.append(
                (
                    mode,
                    foreground,
                    background,
                    ratio(tokens[foreground], tokens[background]),
                    minimum,
                    purpose,
                )
            )
    return rows


def main(argv: list[str]) -> int:
    rows = measure(CSS.read_text(encoding="utf-8"))
    if "--list" in argv:
        print("| Mode | Text or element | On | Ratio | Needs | Use |")
        print("|---|---|---|---|---|---|")
        for mode, fg, bg, value, minimum, purpose in rows:
            print(f"| {mode} | `{fg}` | `{bg}` | {value:.2f} | {minimum} | {purpose} |")
        return 0
    failed = [row for row in rows if row[3] < row[4]]
    for mode, fg, bg, value, minimum, purpose in failed:
        print(f"{mode}: {fg} on {bg} is {value:.2f}:1, needs {minimum}:1 ({purpose})")
    if failed:
        print(f"{len(failed)} pair(s) below the contrast of the skill theming.")
        return 1
    print(f"{len(rows)} pairs of the tokens pass.")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
