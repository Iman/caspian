#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Build the website into a temporary directory and check it without network access."""

import argparse
import importlib.util
import posixpath
import re
import subprocess
import sys
import tempfile
from collections import Counter
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import unquote, urlsplit

SCRIPTS = Path(__file__).resolve().parent
SITE = "https://iman.github.io/caspian/"
# The generator owns the lists of languages and pages; the checks read them from it.
SPEC = importlib.util.spec_from_file_location("build_site", SCRIPTS / "build-site.py")
BUILD = importlib.util.module_from_spec(SPEC)
sys.dont_write_bytecode = True
SPEC.loader.exec_module(BUILD)
LANGUAGES = {code: BUILD.LANGUAGES[code][1] for code in BUILD.PUBLISHED}
# Any other tag means that text such as <address> in a wiki page was read as HTML.
TAGS = set("""html head meta title link script body a header div main nav h1 h2 h3 h4 h5 h6 ul ol li
    footer p br hr em strong code pre blockquote table thead tbody tr th td img s span svg path""".split())


class Page(HTMLParser):
    def __init__(self, text):
        super().__init__()
        self.ids, self.links, self.loads, self.tags = [], [], [], Counter()
        self.alternates, self.meta, self.title, self.canonical, self.root = {}, {}, "", "", {}
        self._title = False
        self.feed(text)

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        self.tags[tag] += 1
        if "id" in attrs:
            self.ids.append(attrs["id"])
        if tag == "html":
            self.root = attrs
        elif tag == "title":
            self._title = True
        elif tag == "meta":
            self.meta[attrs.get("name") or attrs.get("property")] = attrs.get("content")
        elif tag == "a" and "href" in attrs:
            self.links.append(attrs["href"])
        elif tag == "link" and attrs.get("rel") == "canonical":
            self.canonical = attrs["href"]
        elif tag == "link" and attrs.get("rel") == "alternate":
            self.alternates[attrs["hreflang"]] = attrs["href"]
        elif tag == "link":
            self.loads.append(attrs["href"])
        elif "src" in attrs:
            self.loads.append(attrs["src"])
        elif tag == "script" and attrs.get("type") != "application/ld+json":
            self.loads.append("inline script")

    def handle_endtag(self, tag):
        if tag == "title":
            self._title = False

    def handle_data(self, data):
        if self._title:
            self.title += data


def read(site):
    return {p.relative_to(site).as_posix().removesuffix("index.html"): Page(p.read_text(encoding="utf-8"))
            for p in sorted(site.rglob("index.html"))}


def check_links(site, pages):
    errors = []
    for path, page in pages.items():
        for link in page.links + page.loads:
            parts = urlsplit(link)
            if parts.scheme or parts.netloc:
                if "github.com/Iman/caspian/wiki" in link:
                    errors.append(f"{path or '/'}: link to the GitHub wiki: {link}")
                if link in page.loads:
                    errors.append(f"{path or '/'}: loads an external resource: {link}")
                continue
            target = posixpath.normpath(posixpath.join(path or ".", unquote(parts.path or "."))) if parts.path else path
            target = "" if target == "." else target
            if target and (site / target).is_dir():
                target = target.rstrip("/") + "/"
            if target.startswith("..") or not (target in pages or (site / target).is_file()):
                errors.append(f"{path or '/'}: broken link: {link}")
            elif parts.fragment and unquote(parts.fragment) not in pages[target].ids:
                errors.append(f"{path or '/'}: broken anchor: {link}")
    return errors


def check_pages(site, pages, expected):
    errors = []
    if len(pages) != expected:
        errors.append(f"expected {expected} pages, found {len(pages)}")
    for path, page in pages.items():
        where = path or "/"
        first = path.split("/")[0]
        lang = first if first in LANGUAGES else "en"
        if (page.root.get("lang"), page.root.get("dir")) != (lang, LANGUAGES[lang]):
            errors.append(f"{where}: wrong lang or dir: {page.root}")
        if page.tags["h1"] != 1:
            errors.append(f"{where}: {page.tags['h1']} h1 headings")
        unknown = set(page.tags) - TAGS
        if unknown:
            errors.append(f"{where}: text read as HTML tags: {sorted(unknown)}")
        repeated = [i for i, n in Counter(page.ids).items() if n > 1]
        if repeated:
            errors.append(f"{where}: repeated ids: {repeated}")
        if not page.meta.get("description"):
            errors.append(f"{where}: no meta description")
        if path.strip("/").split("/")[-1] in BUILD.EXCLUDED:
            errors.append(f"{where}: a page that the site leaves out")
        if page.canonical != SITE + path:
            errors.append(f"{where}: canonical is {page.canonical}")
        if set(page.alternates) != {*LANGUAGES, "x-default"}:
            errors.append(f"{where}: hreflang set is {sorted(page.alternates)}")
        if page.alternates.get(lang) != page.canonical:
            errors.append(f"{where}: hreflang for its own language is not itself")
        for code, url in page.alternates.items():
            other = pages.get(url.removeprefix(SITE))
            if other is None or other.alternates != page.alternates:
                errors.append(f"{where}: hreflang {code} is not symmetric: {url}")
    for kind, values in (("title", [p.title for p in pages.values()]),
                         ("description", [p.meta.get("description") for p in pages.values()])):
        errors += [f"{kind} used {count} times: {value}" for value, count in Counter(values).items() if count > 1]
    llms = (site / "llms.txt").read_text(encoding="utf-8")
    if "github.com/Iman/caspian/wiki" in llms:
        errors.append("llms.txt links to the GitHub wiki")
    for url in re.findall(re.escape(SITE) + r"[^\s)]*", llms):
        path, _, fragment = url.removeprefix(SITE).partition("#")
        if path not in pages or (fragment and fragment not in pages[path].ids):
            errors.append(f"llms.txt: broken link: {url}")
    listed = re.findall(r"<loc>([^<]+)</loc>", (site / "sitemap.xml").read_text(encoding="utf-8"))
    if sorted(listed) != sorted(SITE + path for path in pages):
        errors.append("sitemap.xml does not list exactly the built pages")
    if re.search(r"url\(|@import", (site / "assets/style.css").read_text(encoding="utf-8")):
        errors.append("style.css loads a resource")
    return errors


def main():
    arguments = argparse.ArgumentParser(description=__doc__)
    arguments.add_argument("--wiki", type=Path, default=SCRIPTS.parent / "docs/wiki")
    args = arguments.parse_args()
    with tempfile.TemporaryDirectory() as temporary:
        site = Path(temporary) / "site"
        subprocess.run([sys.executable, SCRIPTS / "build-site.py", "--wiki", args.wiki, "--output", site], check=True)
        pages = read(site)
        topics = [p for p in args.wiki.glob("*.md")
                  if not p.name.startswith("_") and "." not in p.stem and p.stem not in BUILD.EXCLUDED]
        errors = check_pages(site, pages, (len(topics) + 1) * len(LANGUAGES)) + check_links(site, pages)
        # A README heading that disappears must stop the build.
        name, _, sections = BUILD.HOME["en"]
        readme = (BUILD.ROOT / name).read_text(encoding="utf-8").replace(f"\n## {sections[0]}\n", "\n## Renamed\n")
        try:
            BUILD.readme_home(BUILD.parser(), readme, "en", name)
            errors.append("a missing README heading did not stop the build")
        except SystemExit as error:
            if sections[0] not in str(error):
                errors.append(f"unclear message for a missing README heading: {error}")
        # The link check must be able to fail: plant a missing page and a missing anchor.
        pages[""].links += ["No-Such-Page/", "fa/#no-such-anchor"]
        planted = [e for e in check_links(site, pages) if "no-such" in e.lower()]
        if len(planted) != 2:
            errors.append(f"the link check missed a planted broken link: {planted}")
    for error in errors:
        print(error)
    if errors:
        print(f"FAIL: {len(errors)} website errors")
        return 1
    print(f"PASS: {len(pages)} pages; links, anchors, hreflang, h1, titles and descriptions; planted faults were caught")
    return 0


if __name__ == "__main__":
    sys.exit(main())
