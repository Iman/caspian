#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Check wiki language coverage and literal technical content without network access."""

import argparse
import hashlib
from collections import Counter
from pathlib import Path
import re
import sys

LANGUAGES = ("fa", "ru", "zh", "ar", "tr", "ur")
BASE = "https://github.com/Iman/caspian/wiki/"


def split_code(text):
    """Return the code blocks as (info, content) pairs and the remaining prose."""
    blocks, prose, lines = [], [], text.split("\n")
    i, blank, in_list = 0, True, False
    while i < len(lines):
        line = lines[i]
        fence = re.match(r"( *)(`{3,}|~{3,})(.*)", line)
        if fence:
            pad, mark, info = fence.groups()
            content = []
            i += 1
            while i < len(lines) and not re.fullmatch(rf" *{mark}{mark[0]}* *", lines[i]):
                content.append(re.sub(rf"^ {{0,{len(pad)}}}", "", lines[i]))
                i += 1
            if i == len(lines):
                content.append("<unclosed fence>")
            blocks.append((info.strip(), "\n".join(content)))
            i, blank = i + 1, False
            continue
        # An indented block follows a blank line and is not list continuation.
        if blank and not in_list and line.startswith("    ") and line.strip():
            content = []
            while i < len(lines) and (lines[i].startswith("    ") or not lines[i].strip()):
                content.append(lines[i][4:])
                i += 1
            blocks.append(("", "\n".join(content).rstrip()))
            blank = True
            continue
        blank = not line.strip()
        if not blank and not line.startswith(" "):
            in_list = bool(re.match(r"([-*+]|\d+\.) ", line))
        prose.append(line)
        i += 1
    return blocks, "\n".join(prose)


def literals(text):
    blocks, prose = split_code(text)
    return Counter(blocks), Counter(re.findall(r"`[^`\n]+`", prose))


def check(root):
    errors = []
    sources = sorted(p for p in root.glob("*.md") if not p.name.startswith("_Sidebar") and p.stem.split(".")[-1] not in LANGUAGES)
    # Preserve legacy sidebar files, but never let a translated variant become
    # the global sidebar. Translation parity applies to Navigation.* instead.
    sidebar = root / "_Sidebar.md"
    if not sidebar.exists():
        errors.append("_Sidebar.md: missing default English sidebar")
    else:
        shared = sidebar.read_text(encoding="utf-8")
        if "\n# Caspian\n" not in shared:
            errors.append("_Sidebar.md: default heading must be Caspian")
        navigation = root / "Navigation.md"
        if not navigation.exists():
            errors.append("Navigation.md: missing English navigation")
        else:
            english_links = re.findall(r"^- .*", navigation.read_text(encoding="utf-8"), re.M)
            if re.findall(r"^- .*", shared, re.M) != english_links:
                errors.append("_Sidebar.md: topic links must match English navigation")
        for language in LANGUAGES:
            variant = root / f"_Sidebar.{language}.md"
            if not variant.exists() or variant.read_text(encoding="utf-8") != shared:
                errors.append(f"{variant.name}: must match the default English sidebar")
        for name in re.findall(re.escape(BASE) + r"([A-Za-z_.-]+)", shared):
            if not (root / (name + ".md")).exists():
                errors.append(f"_Sidebar.md: wiki link has no page: {name}")
    for source in sources:
        english = source.read_text(encoding="utf-8")
        expected = literals(english)
        digest = hashlib.sha256(english.encode("utf-8")).hexdigest()
        def tables(text):
            return [line.count("|") for line in split_code(text)[1].splitlines() if line.startswith("|")]
        def headings(text):
            return re.findall(r"^#{1,6} ", split_code(text)[1], re.M)
        def external_links(text):
            return {url for url in re.findall(r"\]\((https?://[^)]+)\)", text) if not url.startswith(BASE)}
        for language in LANGUAGES:
            target = root / f"{source.stem}.{language}.md"
            if not target.exists():
                errors.append(f"{target.name}: missing translation")
                continue
            text = target.read_text(encoding="utf-8")
            if f"<!-- English-source-sha256: {digest} -->" not in text:
                errors.append(f"{target.name}: translation needs review against the current English source")
            found = literals(text)
            for kind, want, have in zip(("code block", "inline code"), expected, found):
                for label, items in (("missing", want - have), ("not in English", have - want)):
                    for item in items.elements():
                        shown = item[1] if isinstance(item, tuple) else item
                        errors.append(f"{target.name}: {kind} {label}: {shown.splitlines()[0] if shown else ''!r}")
            if headings(text) != headings(english):
                errors.append(f"{target.name}: heading structure differs from English")
            if re.search(r"ZXQ[LP]\d|\ufffd", text):
                errors.append(f"{target.name}: unresolved translation marker or encoding error")
            if tables(text) != tables(english):
                errors.append(f"{target.name}: table rows or columns differ from English")
            missing = external_links(english) - external_links(text)
            if missing:
                errors.append(f"{target.name}: missing external source links: {sorted(missing)}")
            for lang in ("", *LANGUAGES):
                suffix = f".{lang}" if lang else ""
                if f"{BASE}{source.stem}{suffix})" not in text:
                    errors.append(f"{target.name}: missing {lang or 'English'} language link")
        for page in [source, *(root / f"{source.stem}.{lang}.md" for lang in LANGUAGES)]:
            if not page.exists():
                continue
            for name in re.findall(re.escape(BASE) + r"([A-Za-z_.-]+)", page.read_text(encoding="utf-8")):
                if not (root / (name + ".md")).exists():
                    errors.append(f"{page.name}: wiki link has no page: {name}")
    return sources, errors


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", nargs="?", type=Path, default=Path(__file__).resolve().parents[1] / "docs/wiki")
    args = parser.parse_args()
    sources, errors = check(args.directory)
    for error in errors:
        print(error)
    if errors:
        print(f"FAIL: {len(errors)} wiki parity errors")
        return 1
    print(f"PASS: {len(sources)} topics in seven languages; code, headings, navigation and wiki targets match")
    return 0


if __name__ == "__main__":
    sys.exit(main())
