#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Build the static website from docs/wiki. The wiki stays the only source of the texts.

    python3 -m venv out/venv
    out/venv/bin/pip install -r scripts/site/requirements.in
    out/venv/bin/python scripts/build-site.py            # writes out/site
"""

import argparse
import html
import json
import posixpath
import re
import shutil
import sys
import unicodedata
from pathlib import Path

from markdown_it import MarkdownIt

ROOT = Path(__file__).resolve().parents[1]
SITE = "https://iman.github.io/caspian/"
REPO = "https://github.com/Iman/caspian"
RELEASE = REPO + "/releases/latest"
NAME = "Caspian-BYOC"
# code: (name of the language, direction, label of the release link, Open Graph locale)
LANGUAGES = {
    "en": ("English", "ltr", "Latest release", "en_GB"),
    "fa": ("فارسی", "rtl", "آخرین نسخه", "fa_IR"),
    "ru": ("Русский", "ltr", "Последний выпуск", "ru_RU"),
    "zh": ("中文", "ltr", "最新版本", "zh_CN"),
    "ar": ("العربية", "rtl", "أحدث إصدار", "ar_AR"),
    "tr": ("Türkçe", "ltr", "Son sürüm", "tr_TR"),
    "ur": ("اردو", "rtl", "تازہ ترین ریلیز", "ur_PK"),
}
WIKI_LINK = re.compile(re.escape(REPO) + r"/wiki(?:/([^#?]*))?(#.*)?$")
IMAGE_LINK = re.compile(re.escape(REPO) + r"/(?:blob|raw)/main/docs/images/([\w.-]+)$")


def page_path(topic, lang):
    """Path of a page below the site root: '', 'Topic/', 'fa/' or 'fa/Topic/'."""
    prefix = "" if lang == "en" else lang + "/"
    return prefix if topic == "Home" else f"{prefix}{topic}/"


def relative(target, source):
    """Relative URL from the page directory `source` to `target` (both site paths)."""
    url = posixpath.relpath(target or ".", source or ".")
    return url + "/" if target == "" or target.endswith("/") else url


def split_name(name):
    stem, _, suffix = name.rpartition(".")
    return (stem, suffix) if suffix in LANGUAGES else (name, "en")


def slug(text):
    """The anchor GitHub gives a heading."""
    kept = (c for c in text.strip().lower() if c in " -" or unicodedata.category(c)[0] in "LNM" or c == "_")
    return "".join(kept).replace(" ", "-")


def plain(inline, links=True):
    """Visible text of an inline token; with links=False, without the link texts."""
    parts, depth = [], 0
    for child in inline.children or []:
        if child.type == "link_open":
            depth += 1
        elif child.type == "link_close":
            depth -= 1
        elif child.type in ("text", "code_inline") and (links or not depth):
            parts.append(child.content)
        elif child.type in ("softbreak", "hardbreak"):
            parts.append(" ")
    return " ".join("".join(parts).split())


def shorten(text, limit=160):
    if len(text) <= limit:
        return text
    cut = text[:limit - 3]
    if " " in cut[limit // 2:]:
        cut = cut[:cut.rindex(" ")]
    return cut.rstrip(" ,;:.") + "..."


def description(tokens, lang):
    """The first real paragraph: top level, not only links, not the page footer."""
    minimum = 12 if lang == "zh" else 30
    body = []
    for token in tokens:
        if token.type == "html_block" and "<!-- Caspian guide navigation" in token.content:
            break
        body.append(token)
    paragraphs = [(body[i + 1], t.level) for i, t in enumerate(body) if t.type == "paragraph_open"]
    for wanted in (lambda level: level == 0, lambda level: True):
        for inline, level in paragraphs:
            if wanted(level) and len(plain(inline, links=False)) >= minimum:
                return shorten(plain(inline))
    # A page that is only a list or only links: its own first texts, joined.
    texts = [plain(inline) for inline, _ in paragraphs] or [plain(t) for t in tokens if t.type == "inline"]
    return shorten(" · ".join(dict.fromkeys(t for t in texts if t)))


def drop_language_bar(tokens):
    """The site header replaces the language links at the top of each wiki page."""
    kinds = [t.type for t in tokens[:5]]
    if kinds == ["html_block", "paragraph_open", "inline", "paragraph_close", "html_block"]:
        hrefs = [c.attrGet("href") for c in tokens[2].children if c.type == "link_open"]
        if len(hrefs) == len(LANGUAGES) and all(WIKI_LINK.match(h) for h in hrefs):
            return tokens[5:]
    return tokens


def parser():
    md = MarkdownIt("commonmark", {"html": True}).enable(["table", "strikethrough"])
    md.add_render_rule("table_open", lambda *a: '<div class="scroll"><table>\n')
    md.add_render_rule("table_close", lambda *a: "</table></div>\n")
    return md


def rewrite(tokens, source, images):
    """Point wiki links and repository images at the site itself; add heading anchors."""
    explicit = set()
    for token in tokens:
        for part in [token, *(token.children or [])]:
            if part.type.startswith("html"):
                explicit.update(re.findall(r'\bid="([^"]+)"', part.content))
    used = set(explicit)
    for i, token in enumerate(tokens):
        if token.type == "heading_open":
            base = slug(plain(tokens[i + 1]))
            anchor, number = base, 0
            while anchor in used and base not in explicit:
                number += 1
                anchor = f"{base}-{number}"
            if anchor not in used:
                token.attrSet("id", anchor)
                used.add(anchor)
        for child in token.children or []:
            # <the apex> in running text is text, not a tag: show it instead of losing it.
            if child.type == "html_inline" and not re.match(r"</?(a|br|div|span)\b|<!--", child.content):
                child.type = "text"
            if child.type == "link_open":
                match = WIKI_LINK.match(child.attrGet("href"))
                if match:
                    topic, lang = split_name(match.group(1) or "Home")
                    child.attrSet("href", relative(page_path(topic, lang), source) + (match.group(2) or ""))
            elif child.type == "image":
                match = IMAGE_LINK.match(child.attrGet("src"))
                if match:
                    images.add(match.group(1))
                    child.attrSet("src", relative("assets/" + match.group(1), source))


def load(wiki):
    md = parser()
    topics = sorted(p.stem for p in wiki.glob("*.md")
                    if not p.name.startswith("_") and split_name(p.stem)[1] == "en")
    pages = {}
    for topic in topics:
        for lang in LANGUAGES:
            name = topic if lang == "en" else f"{topic}.{lang}"
            tokens = drop_language_bar(md.parse((wiki / f"{name}.md").read_text(encoding="utf-8")))
            h1 = [plain(tokens[i + 1]) for i, t in enumerate(tokens) if t.type == "heading_open" and t.tag == "h1"]
            if len(h1) != 1:
                sys.exit(f"{name}.md: expected one level 1 heading, found {len(h1)}")
            pages[topic, lang] = {"tokens": tokens, "h1": h1[0], "description": description(tokens, lang)}
    seen = set()
    for (topic, lang), page in pages.items():
        title = f"{NAME} - {page['h1']}" if topic == "Home" else f"{page['h1']} - {NAME}"
        if title in seen:
            title += f" ({LANGUAGES[lang][0]})"
        if title in seen:
            title += f" [{topic}]"
        seen.add(title)
        page["title"] = title
    return md, topics, pages


def guides(pages, lang):
    """The topic list, in the order and words of Navigation.<lang>.md."""
    result = []
    for token in pages["Navigation", lang]["tokens"]:
        children = token.children or []
        for i, child in enumerate(children):
            if child.type == "link_open":
                match = WIKI_LINK.match(child.attrGet("href"))
                if match:
                    result.append((split_name(match.group(1))[0], children[i + 1].content))
    return result


def render(topic, lang, pages, navigation, body):
    page = pages[topic, lang]
    source = page_path(topic, lang)
    url = SITE + source
    _, direction, release, locale = LANGUAGES[lang]
    e = html.escape

    def link(target):
        return e(relative(target, source))

    def current(yes):
        return ' aria-current="page"' if yes else ""

    alternates = [(code, SITE + page_path(topic, code)) for code in LANGUAGES]
    alternates.append(("x-default", SITE + page_path(topic, "en")))
    image = SITE + ("assets/panel-fa.png" if lang == "fa" else "assets/panel-en.png")
    head = [
        '<meta charset="utf-8">',
        '<meta name="viewport" content="width=device-width, initial-scale=1">',
        '<meta name="referrer" content="no-referrer">',
        f"<title>{e(page['title'])}</title>",
        f'<meta name="description" content="{e(page["description"])}">',
        f'<link rel="canonical" href="{url}">',
        *(f'<link rel="alternate" hreflang="{code}" href="{href}">' for code, href in alternates),
        '<meta property="og:type" content="website">',
        f'<meta property="og:site_name" content="{NAME}">',
        f'<meta property="og:locale" content="{locale}">',
        f'<meta property="og:url" content="{url}">',
        f'<meta property="og:title" content="{e(page["title"])}">',
        f'<meta property="og:description" content="{e(page["description"])}">',
        f'<meta property="og:image" content="{image}">',
        f'<link rel="stylesheet" href="{link("assets/style.css")}">',
    ]
    if topic == "Home":
        data = {
            "@context": "https://schema.org",
            "@type": "SoftwareApplication",
            "name": NAME,
            "description": page["description"],
            "inLanguage": lang,
            "url": url,
            "operatingSystem": "Windows, macOS, Linux, Raspberry Pi",
            "license": "https://spdx.org/licenses/AGPL-3.0-or-later.html",
            "downloadUrl": RELEASE,
            "offers": {"@type": "Offer", "price": "0"},
        }
        text = json.dumps(data, ensure_ascii=False, indent=1).replace("<", "\\u003c")
        head.append(f'<script type="application/ld+json">\n{text}\n</script>')
    switcher = "\n".join(
        f'<a href="{link(page_path(topic, code))}" lang="{code}" hreflang="{code}"{current(code == lang)}>{name}</a>'
        for code, (name, *_) in LANGUAGES.items())
    topics = "\n".join(
        f'<li><a href="{link(page_path(other, lang))}"{current(other == topic)}>{e(label)}</a></li>'
        for other, label in navigation)
    heading = e(pages["Navigation", lang]["h1"])
    outbound = f'<a href="{REPO}">GitHub</a>\n<a href="{RELEASE}">{release}</a>'
    newline = "\n"
    return f"""<!DOCTYPE html>
<html lang="{lang}" dir="{direction}">
<head>
{newline.join(head)}
</head>
<body>
<a class="skip" href="#content">{e(page['h1'])}</a>
<header>
<div class="bar">
<a class="brand" href="{link(page_path("Home", lang))}">{NAME}</a>
<a class="to-topics" href="#guides">{heading}</a>
{outbound}
</div>
<div class="languages">
{switcher}
</div>
</header>
<div class="layout">
<main id="content">
{body}</main>
<nav class="topics" id="guides" aria-labelledby="guides-heading">
<h2 id="guides-heading">{heading}</h2>
<ul>
{topics}
</ul>
</nav>
</div>
<footer>
{outbound}
</footer>
</body>
</html>
"""


def sitemap(topics):
    out = ['<?xml version="1.0" encoding="UTF-8"?>',
           '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">']
    for topic in topics:
        links = [(code, SITE + page_path(topic, code)) for code in LANGUAGES]
        links.append(("x-default", SITE + page_path(topic, "en")))
        alternates = "".join(f'<xhtml:link rel="alternate" hreflang="{c}" href="{u}"/>' for c, u in links)
        out += [f"<url><loc>{SITE}{page_path(topic, lang)}</loc>{alternates}</url>" for lang in LANGUAGES]
    return "\n".join(out + ["</urlset>", ""])


def build(wiki, output):
    md, topics, pages = load(wiki)
    if output.exists():
        if any(output.iterdir()) and not (output / "sitemap.xml").exists():
            sys.exit(f"{output}: not empty and not an earlier build; refusing to replace it")
        shutil.rmtree(output)
    (output / "assets").mkdir(parents=True)
    images = {"panel-en.png", "panel-fa.png"}
    navigation = {}
    for lang in LANGUAGES:
        navigation[lang] = guides(pages, lang)
    for (topic, lang), page in pages.items():
        source = page_path(topic, lang)
        rewrite(page["tokens"], source, images)
        body = md.renderer.render(page["tokens"], md.options, {})
        target = output / source
        target.mkdir(parents=True, exist_ok=True)
        (target / "index.html").write_text(
            render(topic, lang, pages, navigation[lang], body), encoding="utf-8", newline="\n")
    for name in sorted(images):
        shutil.copyfile(ROOT / "docs/images" / name, output / "assets" / name)
    shutil.copyfile(ROOT / "scripts/site/style.css", output / "assets/style.css")
    shutil.copyfile(ROOT / "llms.txt", output / "llms.txt")
    (output / "robots.txt").write_text(f"User-agent: *\nAllow: /\n\nSitemap: {SITE}sitemap.xml\n",
                                       encoding="utf-8", newline="\n")
    (output / "sitemap.xml").write_text(sitemap(topics), encoding="utf-8", newline="\n")
    return len(pages)


def main():
    arguments = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    arguments.add_argument("--wiki", type=Path, default=ROOT / "docs/wiki")
    arguments.add_argument("--output", type=Path, default=ROOT / "out/site")
    args = arguments.parse_args()
    count = build(args.wiki, args.output)
    print(f"Built {count} pages in {args.output}")


if __name__ == "__main__":
    main()
