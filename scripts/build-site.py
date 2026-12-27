#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Build the static website from docs/wiki and the README files, which stay the only
sources of the texts.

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
from collections import Counter
from pathlib import Path

from markdown_it import MarkdownIt

ROOT = Path(__file__).resolve().parents[1]
SITE = "https://iman.github.io/caspian/"
REPO = "https://github.com/Iman/caspian"
RELEASE = REPO + "/releases/latest"
NAME = "Caspian-BYOC"
# The languages the site publishes. Add one here to publish it: it also needs an
# entry in HOME (its README) and in LANGUAGES below.
PUBLISHED = ("en", "fa", "ru", "zh")

# The sign beside the language links: a Chinese character and a Latin letter.
LANGUAGE_ICON = (
    '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" '
    'stroke-linejoin="round" aria-hidden="true"><path d="M2 5.5h11M7.5 3v2.5M11 5.5c-1 4.5-4.5 8-8.5 10M4.5 5.5'
    'c1 3.5 3.5 6.3 6.5 8"/><path d="M11.5 21.5l5-12 5 12M13.2 17.5h6.6"/></svg>')
# code: (name of the language, direction, label of the release link, Open Graph locale, menu title)
LANGUAGES = {
    "en": ("English", "ltr", "Latest release", "en_GB", "Caspian guides"),
    "fa": ("فارسی", "rtl", "آخرین نسخه", "fa_IR", "راهنمای کاسپین"),
    "ru": ("Русский", "ltr", "Последний выпуск", "ru_RU", "Руководства Caspian"),
    "zh": ("中文", "ltr", "最新版本", "zh_CN", "Caspian 指南"),
    "ar": ("العربية", "rtl", "أحدث إصدار", "ar_AR", "أدلة Caspian"),
    "tr": ("Türkçe", "ltr", "Son sürüm", "tr_TR", "Caspian kılavuzları"),
    "ur": ("اردو", "rtl", "تازہ ترین ریلیز", "ur_PK", "Caspian رہنما"),
}
# The home page: the README of the language, the end of its title, and the level 2
# sections to show, in this order. The text before the first section is the opening.
HOME = {
    "en": ("README.md", "home hotspot for your own proxy", (
        "Description", "Requirements", "Connection methods", "Install Caspian", "Operate Caspian",
        "Limits", "Licence")),
    "fa": ("README.fa.md", "هات‌اسپات خانگی برای پروکسی شما", (
        "شرح", "نیازمندی‌ها", "روش‌های اتصال", "نصب کاسپین", "کار با کاسپین",
        "محدودیت‌ها", "پروانه")),
    "ru": ("README.ru.md", "домашняя точка доступа для вашего прокси", (
        "Описание", "Требования", "Способы подключения", "Установка Caspian", "Работа с Caspian",
        "Ограничения", "Лицензия")),
    "zh": ("README.zh.md", "使用您自己代理的家庭热点", (
        "产品说明", "系统要求", "连接方式", "安装 Caspian", "使用 Caspian", "使用限制", "许可证")),
}
# The menu, in the order a new user needs. A topic not listed here is added at the end.
ORDER = ("Getting-Started", "Installation", "Install-Windows", "Install-macOS", "Install-Linux",
         "Panel-and-Configuration", "Protocols-and-Transports", "Troubleshooting", "SNI-Spoofing",
         "Security-and-Privacy", "Architecture", "Development-and-Testing", "Releases-and-Maintenance",
         "Licence-and-Credits", "Third-Party-Credits")
# Wiki pages for wiki editors. Links to them go to the home page of the site.
# The wiki's own Home is a table of the other pages, which the menu already is.
EXCLUDED = ("Home", "Page-Template", "Documentation-Map", "Translations", "Caspian-wiki", "Navigation")
WIKI_LINK = re.compile(re.escape(REPO) + r"/wiki(?:/([^#?]*))?(#.*)?$")
IMAGE_LINK = re.compile(r"(?:" + re.escape(REPO) + r"/(?:blob|raw)/main/)?docs/images/([\w.-]+)$")
README_LINK = re.compile(r"(?:" + re.escape(REPO) + r"/blob/[^/]+/)?README(?:\.(\w\w))?\.md$")


def page_path(topic, lang):
    """Path of a page below the site root: '', 'Topic/', 'fa/' or 'fa/Topic/'."""
    prefix = "" if lang == "en" else lang + "/"
    return prefix if topic == "Home" else f"{prefix}{topic}/"


def wiki_target(match):
    """The site page for a wiki link: (topic, lang, fragment). An unpublished
    language becomes English; an excluded page becomes the home page."""
    topic, lang = split_name(match.group(1) or "Home")
    lang = lang if lang in PUBLISHED else "en"
    if topic in EXCLUDED:
        return "Home", lang, ""
    return topic, lang, match.group(2) or ""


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


def candidates(tokens, lang):
    """Paragraphs that can describe a page: top level, so not a quoted note or a list,
    with text of their own besides links, and before the page footer."""
    minimum = 12 if lang == "zh" else 30
    found = []
    for i, token in enumerate(tokens):
        if token.type == "html_block" and "<!-- Caspian guide navigation" in token.content:
            break
        if token.type == "paragraph_open" and token.level == 0:
            if len(plain(tokens[i + 1], links=False)) >= minimum:
                found.append(plain(tokens[i + 1]))
    return found


def describe(pages):
    """Give each page its own description. A paragraph that several topics repeat is a
    note or boilerplate, so it describes none of them."""
    repeated = Counter((lang, text) for (_, lang), page in pages.items()
                       for text in set(page["candidates"]))
    used = set()
    for (topic, lang), page in pages.items():
        own = [shorten(text) for text in page["candidates"] if repeated[lang, text] == 1]
        chosen = next((text for text in own if text not in used), None)
        if chosen is None and page["candidates"]:
            # A short page whose paragraphs other pages share: its name makes it distinct,
            # and the paragraph nearest the end is the one about the page, not a preface.
            chosen = shorten(f"{page['h1']}: {page['candidates'][-1]}")
        if chosen is None or chosen in used:
            texts = [plain(t) for t in page["tokens"] if t.type == "inline"]
            chosen = shorten(f"{page['h1']}: " + " · ".join(dict.fromkeys(x for x in texts if x and x != page["h1"])))
        used.add(chosen)
        page["description"] = chosen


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
    def image(renderer, tokens, i, options, env):
        # A diagram or a screenshot is small on a phone: a tap opens it at full size.
        picture = renderer.image(tokens, i, options, env)
        return f'<a class="picture" href="{html.escape(tokens[i].attrGet("src"))}">{picture}</a>'

    md.add_render_rule("image", image)
    md.add_render_rule("table_open", lambda *a: '<div class="scroll"><table>\n')
    md.add_render_rule("table_close", lambda *a: "</table></div>\n")
    return md


def link_language(href):
    """The language a link leads to, when it is a wiki page or a README."""
    match = WIKI_LINK.match(href)
    if match:
        return split_name(match.group(1) or "Home")[1]
    match = README_LINK.match(href)
    return (match.group(1) or "en") if match else None


def drop_unpublished(children):
    """Remove a link named after a language the site does not publish, with its separator."""
    names = {name: code for code, (name, *_) in LANGUAGES.items()}
    kept, i = [], 0
    while i < len(children):
        child = children[i]
        if (child.type == "link_open" and i + 2 < len(children) and children[i + 2].type == "link_close"
                and names.get(children[i + 1].content) not in (None, *PUBLISHED)
                and link_language(child.attrGet("href")) not in (None, *PUBLISHED)):
            i += 3
            if kept and kept[-1].type == "text" and kept[-1].content.rstrip().endswith("|"):
                kept[-1].content = kept[-1].content.rstrip()[:-1].rstrip()
            elif i < len(children) and children[i].type == "text":
                children[i].content = re.sub(r"^\s*\|\s*", "", children[i].content)
            continue
        kept.append(child)
        i += 1
    return kept


def drop_blocks(tokens, note):
    """Leave out what the site cannot show: Mermaid source, and a paragraph that is
    only a link back to a page the site does not have. Put note where a diagram was, so
    that text such as "the arrangements below" is not left pointing at nothing.
    Return the diagrams left out."""
    kept, omitted, heading, i = [], [], "", 0
    while i < len(tokens):
        token = tokens[i]
        if token.type == "heading_open":
            heading = plain(tokens[i + 1])
        if token.type == "fence" and token.info.strip() == "mermaid":
            omitted.append(heading)
            kept += note
            i += 1
            continue
        if token.type == "paragraph_open" and token.level == 0:
            children = tokens[i + 1].children or []
            visible = [c for c in children if not (c.type == "text" and not c.content)]
            if len(visible) == 3 and visible[0].type == "link_open":
                match = WIKI_LINK.match(visible[0].attrGet("href"))
                if match and split_name(match.group(1) or "Home")[0] in EXCLUDED:
                    i += 3
                    continue
        kept.append(token)
        i += 1
    return kept, omitted


def rewrite(tokens, source, images):
    """Point wiki links and repository files at the right place; add heading anchors."""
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
        if token.children:
            token.children = drop_unpublished(token.children)
        for child in token.children or []:
            # <the apex> in running text is text, not a tag: show it instead of losing it.
            if child.type == "html_inline" and not re.match(r"</?(a|br|div|span|code)\b|<!--", child.content):
                child.type = "text"
            if child.type == "link_open":
                href = child.attrGet("href")
                match = WIKI_LINK.match(href)
                if match:
                    topic, lang, fragment = wiki_target(match)
                    child.attrSet("href", relative(page_path(topic, lang), source) + fragment)
                elif not re.match(r"[a-z]+:|#", href):
                    # A path in the repository, as the README writes it.
                    child.attrSet("href", f"{REPO}/blob/main/{href}")
            elif child.type == "image":
                match = IMAGE_LINK.match(child.attrGet("src"))
                if match:
                    images.add(match.group(1))
                    child.attrSet("src", relative("assets/" + match.group(1), source))


def readme_home(md, text, lang, name):
    """The home page of a language, cut out of its README by the headings in HOME."""
    tokens = md.parse(text)
    starts = [i for i, t in enumerate(tokens) if t.type == "heading_open" and t.tag in ("h1", "h2")]
    titles = [plain(tokens[i + 1]) for i in starts]
    if not starts or tokens[starts[0]].tag != "h1":
        sys.exit(f"{name}: the level 1 heading is missing")

    def section(at):
        end = starts[at + 1] if at + 1 < len(starts) else len(tokens)
        # The README wraps parts in <div dir=...>; the page sets the direction itself.
        return [t for t in tokens[starts[at]:end]
                if not (t.type == "html_block" and re.fullmatch(r"(\s*</?div[^>]*>)+\s*", t.content))]

    opening = section(0)
    body, download = opening[:3], []
    for i, token in enumerate(opening):
        if token.type != "paragraph_open" or token.level:
            continue
        inline = opening[i + 1]
        children = inline.children or []
        links = [n for n, c in enumerate(children) if c.type == "link_open" and c.attrGet("href") == RELEASE]
        if links and not download:
            # "Download latest release | Open wiki": keep the first link, as a button.
            end = next(n for n in range(links[0], len(children)) if children[n].type == "link_close")
            children[links[0]].attrSet("class", "button")
            inline.children = children[links[0]:end + 1]
            download = opening[i:i + 3]
        elif len(plain(inline, links=False)) >= 12 or any(
                c.type == "image" and IMAGE_LINK.match(c.attrGet("src")) for c in children):
            body += opening[i:i + 3]
    body += download
    screenshot = False
    for wanted in HOME[lang][2]:
        if wanted not in titles:
            sys.exit(f"{name}: the section '## {wanted}' is missing; the home page needs it (HOME in build-site.py)")
        part = section(titles.index(wanted))
        i = 0
        while i < len(part):
            images = [c for c in (part[i + 1].children or []) if c.type == "image"] \
                if part[i].type == "paragraph_open" else []
            # One screenshot of the panel; the other pictures of a section stay on GitHub.
            if images and not all(re.search(r"panel-\w+\.png$", c.attrGet("src")) for c in images):
                i += 3
                continue
            screenshot = screenshot or bool(images)
            body.append(part[i])
            i += 1
    if not download:
        sys.exit(f"{name}: no link to the latest release before the first section")
    if not screenshot:
        sys.exit(f"{name}: no panel screenshot (docs/images/panel-*.png) in the sections of the home page")
    return body


def load(wiki):
    md = parser()
    english = {p.stem for p in wiki.glob("*.md")
               if not p.name.startswith("_") and split_name(p.stem)[1] == "en"}
    topics = sorted(english - set(EXCLUDED), key=lambda t: (ORDER.index(t) if t in ORDER else len(ORDER), t))
    pages, omitted = {}, []
    for topic in ["Home", *topics]:
        for lang in PUBLISHED:
            if topic == "Home":
                if lang not in HOME:
                    sys.exit(f"language '{lang}' is published but HOME in build-site.py has no README for it")
                name = HOME[lang][0]
                tokens = readme_home(md, (ROOT / name).read_text(encoding="utf-8"), lang, name)
            else:
                name = f"{topic}.md" if lang == "en" else f"{topic}.{lang}.md"
                tokens = drop_language_bar(md.parse((wiki / name).read_text(encoding="utf-8")))
            label = {"en": "See this diagram on GitHub", "fa": "دیدن این نمودار در GitHub",
                     "ru": "Посмотреть эту схему на GitHub", "zh": "在 GitHub 上查看此图"}[lang]
            note = md.parse(f"[{label}]({REPO}/blob/main/docs/wiki/{name})")
            tokens, diagrams = drop_blocks(tokens, note)
            omitted += [f"{name}, under '{heading}'" for heading in diagrams]
            h1 = [plain(tokens[i + 1]) for i, t in enumerate(tokens) if t.type == "heading_open" and t.tag == "h1"]
            if len(h1) != 1:
                sys.exit(f"{name}: expected one level 1 heading, found {len(h1)}")
            pages[topic, lang] = {"tokens": tokens, "h1": h1[0], "candidates": candidates(tokens, lang)}
    describe(pages)
    seen = set()
    for (topic, lang), page in pages.items():
        title = f"{NAME} - {HOME[lang][1]}" if topic == "Home" else f"{page['h1']} - {NAME}"
        if title in seen:
            title += f" ({LANGUAGES[lang][0]})"
        if title in seen:
            title += f" [{topic}]"
        seen.add(title)
        page["title"] = title
    return md, topics, pages, omitted


def guides(wiki, md, topics, lang):
    """The menu: the site's order, with the words of Navigation.<lang>.md."""
    name = "Navigation.md" if lang == "en" else f"Navigation.{lang}.md"
    labels = {}
    for token in md.parse((wiki / name).read_text(encoding="utf-8")):
        children = token.children or []
        for i, child in enumerate(children):
            if child.type == "link_open":
                match = WIKI_LINK.match(child.attrGet("href"))
                if match:
                    labels[split_name(match.group(1) or "Home")[0]] = children[i + 1].content
    missing = [t for t in topics if t not in labels]
    if missing:
        sys.exit(f"{name}: no menu entry for {', '.join(missing)}")
    return [(topic, labels[topic]) for topic in topics]


def llms(text):
    """llms.txt with its wiki links changed to the pages of the site."""
    def page(match):
        topic, lang, fragment = wiki_target(match)
        return SITE + page_path(topic, lang) + fragment
    return re.sub(re.escape(REPO) + r"/wiki(?:/([^#?\s)]*))?(#[^\s)]*)?", page, text)


def render(topic, lang, pages, navigation, body):
    page = pages[topic, lang]
    source = page_path(topic, lang)
    url = SITE + source
    _, direction, release, locale, heading = LANGUAGES[lang]
    e = html.escape

    def link(target):
        return e(relative(target, source))

    def current(yes):
        return ' aria-current="page"' if yes else ""

    alternates = [(code, SITE + page_path(topic, code)) for code in PUBLISHED]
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
        for code, name in ((code, LANGUAGES[code][0]) for code in PUBLISHED))
    topics = "\n".join(
        f'<li><a href="{link(page_path(other, lang))}"{current(other == topic)}>{e(label)}</a></li>'
        for other, label in navigation)
    heading = e(heading)
    if topic == "Home":
        # Beside the download button the README gives, a button to the guides.
        body = re.sub(r'(<a [^>]*class="button">.*?</a>)', rf'\1 <a class="button plain" href="#guides">{heading}</a>',
                      body, count=1)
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
{LANGUAGE_ICON}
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
        links = [(code, SITE + page_path(topic, code)) for code in PUBLISHED]
        links.append(("x-default", SITE + page_path(topic, "en")))
        alternates = "".join(f'<xhtml:link rel="alternate" hreflang="{c}" href="{u}"/>' for c, u in links)
        out += [f"<url><loc>{SITE}{page_path(topic, lang)}</loc>{alternates}</url>" for lang in PUBLISHED]
    return "\n".join(out + ["</urlset>", ""])


def build(wiki, output):
    md, topics, pages, omitted = load(wiki)
    if output.exists():
        if any(output.iterdir()) and not (output / "sitemap.xml").exists():
            sys.exit(f"{output}: not empty and not an earlier build; refusing to replace it")
        shutil.rmtree(output)
    (output / "assets").mkdir(parents=True)
    images = {"panel-en.png", "panel-fa.png"}
    navigation = {}
    for lang in PUBLISHED:
        navigation[lang] = guides(wiki, md, topics, lang)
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
    (output / "llms.txt").write_text(llms((ROOT / "llms.txt").read_text(encoding="utf-8")),
                                     encoding="utf-8", newline="\n")
    (output / "robots.txt").write_text(f"User-agent: *\nAllow: /\n\nSitemap: {SITE}sitemap.xml\n",
                                       encoding="utf-8", newline="\n")
    (output / "sitemap.xml").write_text(sitemap(["Home", *topics]), encoding="utf-8", newline="\n")
    return len(pages), omitted


def main():
    arguments = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    arguments.add_argument("--wiki", type=Path, default=ROOT / "docs/wiki")
    arguments.add_argument("--output", type=Path, default=ROOT / "out/site")
    args = arguments.parse_args()
    count, omitted = build(args.wiki, args.output)
    for diagram in omitted:
        print(f"Diagram left out (no SVG): {diagram}")
    print(f"Built {count} pages in {args.output}")


if __name__ == "__main__":
    main()
