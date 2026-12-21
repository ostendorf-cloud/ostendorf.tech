"""Checks that privacy.yaml describes what the site does.

The file has the schema of the skill `website` (`references/privacy-report.md`):

- `hosting`: `provider`, `country`;
- `logs`: `fields`, `retention_days`;
- `forms[]`: `fields`, `purpose`, `recipient`, `retention`;
- `third_parties[]`: `name`, `purpose`, `data`, `country`, `legal_basis`, and `origin` for an
  entry that names an origin of the content security policy;
- `storage[]`: `key`, `purpose`, `duration`, `necessary`.

The check fails when

- a key of the schema is missing (an empty list is written `[]`);
- an origin in the content security policy of `build/web/static-server.yaml` (`csp.connect` and
  `csp.img`, except `data:` and `blob:`) has no entry in `third_parties` whose `origin` names it;
- a `localStorage` or `sessionStorage` key, or a cookie, that the code of `web` writes has no
  `storage` entry, or a `storage` entry has no code behind it;
- `third_parties` has an `origin` that the policy does not allow.

`origin` is not a key of the skill schema. It is optional: a party that is no origin of the
policy (a proxy, a service called from the server) has none.

Python has no YAML parser in its standard library, so this script reads the subset that
privacy.yaml and the manifest use: maps, lists of maps, lists of scalars, flow lists on one line,
and scalars.

Usage:
    python scripts/check_privacy.py
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
PRIVACY = ROOT / "privacy.yaml"
MANIFEST = ROOT / "build" / "web" / "static-server.yaml"
SITE = ROOT / "web"

SCHEMA = {
    "hosting": ("provider", "country"),
    "logs": ("fields", "retention_days"),
}
ITEM_SCHEMA = {
    "forms": ("fields", "purpose", "recipient", "retention"),
    "third_parties": ("name", "purpose", "data", "country", "legal_basis"),
    "storage": ("key", "purpose", "duration", "necessary"),
}
# Only the code of the site is read. Tests, scripts and build output name keys as examples.
SOURCE_SUFFIXES = (".vue", ".ts", ".js")
SKIPPED_PARTS = {"node_modules", ".nuxt", ".output", "tests", "e2e", "scripts"}

Value = str | int | bool | list["Value"] | dict[str, "Value"]


class YamlError(ValueError):
    """The text is not in the subset."""


def scalar(text: str) -> Value:
    text = text.strip()
    if text.startswith("[") and text.endswith("]"):
        inner = text[1:-1].strip()
        return [scalar(part) for part in inner.split(",")] if inner else []
    if len(text) >= 2 and text[0] == text[-1] and text[0] in "\"'":
        return text[1:-1]
    if text in ("true", "false"):
        return text == "true"
    if re.fullmatch(r"-?\d+", text):
        return int(text)
    return text


def strip_comment(line: str) -> str:
    """Removes a comment. A `#` starts one at the line start or after a space, outside quotes."""
    quote = ""
    for index, char in enumerate(line):
        if quote:
            if char == quote:
                quote = ""
        elif char in "\"'":
            quote = char
        elif char == "#" and (index == 0 or line[index - 1] == " "):
            return line[:index]
    return line


def parse(text: str) -> dict[str, Value]:
    """Parses the subset into dicts, lists and scalars."""
    lines: list[tuple[int, str]] = []
    for raw in text.splitlines():
        line = strip_comment(raw).rstrip()
        if line.strip():
            lines.append((len(line) - len(line.lstrip(" ")), line.strip()))
    value, position = block(lines, 0, 0)
    if position != len(lines) or not isinstance(value, dict):
        raise YamlError("the top level is not a map")
    return value


def split_pair(text: str) -> tuple[str, str]:
    key, separator, rest = text.partition(":")
    if not separator or (rest and not rest.startswith(" ")):
        raise YamlError(f"not a key: {text!r}")
    return key.strip(), rest.strip()


def block(lines: list[tuple[int, str]], position: int, indent: int) -> tuple[Value, int]:
    if position >= len(lines):
        raise YamlError("a block is missing")
    if lines[position][1].startswith("- ") or lines[position][1] == "-":
        return sequence(lines, position, lines[position][0])
    return mapping(lines, position, lines[position][0])


def mapping(
    lines: list[tuple[int, str]], position: int, indent: int
) -> tuple[dict[str, Value], int]:
    result: dict[str, Value] = {}
    while position < len(lines) and lines[position][0] == indent:
        text = lines[position][1]
        if text.startswith("- "):
            break
        key, rest = split_pair(text)
        position += 1
        if rest:
            result[key] = scalar(rest)
        elif position < len(lines) and (
            lines[position][0] > indent
            or (lines[position][0] == indent and lines[position][1].startswith("- "))
        ):
            result[key], position = block(lines, position, lines[position][0])
        else:
            result[key] = ""
    if position < len(lines) and lines[position][0] > indent:
        raise YamlError(f"unexpected indent: {lines[position][1]!r}")
    return result, position


def sequence(lines: list[tuple[int, str]], position: int, indent: int) -> tuple[list[Value], int]:
    result: list[Value] = []
    while (
        position < len(lines)
        and lines[position][0] == indent
        and lines[position][1].startswith("-")
    ):
        text = lines[position][1][1:].strip()
        if not text:
            position += 1
            item, position = block(lines, position, lines[position][0])
            result.append(item)
        elif re.fullmatch(r"[\w.-]+:", text) and not (
            position + 1 < len(lines) and lines[position + 1][0] > indent
        ):
            # `data:` and `blob:` are sources of the policy, not keys.
            result.append(text)
            position += 1
        elif (
            ":" in text
            and not text.startswith(("[", '"', "'"))
            and re.match(r"[\w.-]+:( |$)", text)
        ):
            # A map whose first pair is on the dash line: read it with the dash as a space.
            lines[position] = (indent + 2, text)
            item, position = mapping(lines, position, indent + 2)
            result.append(item)
        else:
            result.append(scalar(text))
            position += 1
    return result, position


def load(path: Path) -> dict[str, Value]:
    try:
        return parse(path.read_text(encoding="utf-8"))
    except (YamlError, IndexError) as error:
        raise YamlError(f"{path.name}: {error}") from error


def schema_problems(data: dict[str, Value]) -> list[str]:
    """Missing keys, and entries that miss a key."""
    problems: list[str] = []
    for section, keys in SCHEMA.items():
        entry = data.get(section)
        if not isinstance(entry, dict):
            problems.append(f"privacy.yaml: `{section}` is missing or not a map")
            continue
        problems += [
            f"privacy.yaml: `{section}.{key}` is missing" for key in keys if key not in entry
        ]
    for section, keys in ITEM_SCHEMA.items():
        entries = data.get(section)
        if not isinstance(entries, list):
            problems.append(f"privacy.yaml: `{section}` is missing, write an empty list as `[]`")
            continue
        for number, entry in enumerate(entries, start=1):
            if not isinstance(entry, dict):
                problems.append(f"privacy.yaml: `{section}` entry {number} is not a map")
                continue
            problems += [
                f"privacy.yaml: `{section}` entry {number} has no `{key}`"
                for key in keys
                if key not in entry
            ]
    return problems


def csp_origins(manifest: dict[str, Value]) -> list[str]:
    """The sources of the content security policy that are not the site itself."""
    csp = manifest.get("csp")
    if not isinstance(csp, dict):
        return []
    origins: list[str] = []
    for directive in ("connect", "img"):
        values = csp.get(directive, [])
        if isinstance(values, list):
            origins += [str(v) for v in values if str(v) not in ("data:", "blob:", "'self'")]
    return origins


def origin_problems(data: dict[str, Value], origins: list[str]) -> list[str]:
    third = data.get("third_parties")
    named = {
        str(entry.get("origin"))
        for entry in (third if isinstance(third, list) else [])
        if isinstance(entry, dict) and "origin" in entry
    }
    problems = [
        f"build/web/static-server.yaml: the origin {origin} is in the content security policy "
        "and has no entry in `third_parties` (name it in `origin`)"
        for origin in origins
        if origin not in named
    ]
    problems += [
        f"privacy.yaml: `third_parties` names {origin}, which the policy does not allow"
        for origin in sorted(named - set(origins))
    ]
    return problems


STORAGE_CALL = re.compile(
    r"""(?:local|session)Storage\s*\.\s*(?:get|set|remove)Item\(\s*['"]([^'"]+)['"]"""
)
STORAGE_KEY = re.compile(r"""\b\w*[sS]torage[kK]ey\w*\s*[:=]\s*['"]([^'"]+)['"]""")
COOKIE = re.compile(r"""\buse(?:Cookie)\(\s*['"]([^'"]+)['"]""")
COOKIE_KEY = re.compile(r"""\bcookieKey\s*:\s*['"]([^'"]+)['"]""")
DOCUMENT_COOKIE = re.compile(r"""document\s*\.\s*cookie\s*=\s*[`'"]([^=`'"]+)=""")


def source_files() -> list[Path]:
    files: list[Path] = []
    for path in sorted(SITE.rglob("*")):
        relative = path.relative_to(SITE)
        if not path.is_file() or path.suffix not in SOURCE_SUFFIXES:
            continue
        if SKIPPED_PARTS & set(relative.parts):
            continue
        files.append(path)
    return files


def written_keys(files: list[Path]) -> dict[str, str]:
    """Maps each stored key or cookie that the code names to the first file that names it."""
    found: dict[str, str] = {}
    for path in files:
        text = path.read_text(encoding="utf-8", errors="replace")
        for pattern in (STORAGE_CALL, STORAGE_KEY, COOKIE, COOKIE_KEY, DOCUMENT_COOKIE):
            for key in pattern.findall(text):
                found.setdefault(key, str(path.relative_to(ROOT)))
    return found


def storage_problems(data: dict[str, Value], found: dict[str, str]) -> list[str]:
    entries = data.get("storage")
    listed = {
        str(entry.get("key"))
        for entry in (entries if isinstance(entries, list) else [])
        if isinstance(entry, dict)
    }
    problems = [
        f"{where}: the key {key!r} is stored and has no `storage` entry in privacy.yaml"
        for key, where in found.items()
        if key not in listed
    ]
    problems += [
        f"privacy.yaml: the `storage` entry {key!r} has no code that writes it"
        for key in sorted(listed - set(found))
    ]
    return problems


def problems() -> list[str]:
    try:
        data = load(PRIVACY)
        manifest = load(MANIFEST)
    except (OSError, YamlError) as error:
        return [str(error)]
    found = schema_problems(data)
    found += origin_problems(data, csp_origins(manifest))
    found += storage_problems(data, written_keys(source_files()))
    return found


def main() -> int:
    found = problems()
    for problem in found:
        print(f"check_privacy: {problem}", file=sys.stderr)
    if found:
        return 1
    print("check_privacy: privacy.yaml matches the policy and the stored keys of the site")
    return 0


if __name__ == "__main__":
    sys.exit(main())
