#!/usr/bin/env python3
"""Fit an assembled release body into GitHub's release-body limit.

The release body accumulates WHATSNEW sections since the last stable
tag, in two language blocks separated by the "<!-- en -->" marker
(internal/hub/versioncheck.go splits the body on it). On a long history
the body outgrows the GitHub API's 125000-character limit and creating
the release fails with 422. This script drops whole oldest sections
from each language block until the body fits the budget and appends a
pointer to the full WHATSNEW at the released tag. The newest section of
each block is never dropped; the marker and the block order survive,
so the hub keeps showing the reader their language.

Usage: python3 scripts/fit-release-notes.py notes.md <tag> [budget]
"""
import re
import sys

MARKER = "\n\n<!-- en -->\n\n"
DEFAULT_BUDGET = 120000


def split_sections(block):
    """Split a language block into sections, newest first."""
    return [p for p in re.split(r"(?m)(?=^## v)", block) if p.strip()]


def fit(block, budget, link):
    """Drop oldest whole sections until block+link fits; keep the newest."""
    sections = split_sections(block)
    if not sections:
        return block, 0
    dropped = 0
    while len(sections) > 1 and len("".join(sections)) + len(link) > budget:
        sections.pop()
        dropped += 1
    text = "".join(sections)
    if dropped:
        text = text.rstrip("\n") + "\n" + link
    return text, dropped


def main():
    path, tag = sys.argv[1], sys.argv[2]
    budget = int(sys.argv[3]) if len(sys.argv) > 3 else DEFAULT_BUDGET
    with open(path, encoding="utf-8") as f:
        text = f.read()
    ru_link = ("\nБолее ранние изменения — в [WHATSNEW.md]"
               f"(https://github.com/piqab/nkt/blob/{tag}/WHATSNEW.md) этого тега.\n")
    en_link = ("\nEarlier changes — in [WHATSNEW.en.md]"
               f"(https://github.com/piqab/nkt/blob/{tag}/WHATSNEW.en.md) at this tag.\n")
    if MARKER in text:
        ru, en = text.split(MARKER, 1)
        per = (budget - len(MARKER)) // 2
        ru, d_ru = fit(ru, per, ru_link)
        en, d_en = fit(en, per, en_link)
        out = ru + MARKER + en
    else:
        ru, d_ru = fit(text, budget, ru_link)
        d_en = 0
        out = ru
    if len(out) > budget:
        sys.exit(f"fit-release-notes: body still {len(out)} chars over budget {budget} — "
                 "a single section is too long, shorten it in WHATSNEW")
    with open(path, "w", encoding="utf-8") as f:
        f.write(out)
    if d_ru or d_en:
        print(f"fit-release-notes: dropped {d_ru} ru + {d_en} en oldest sections, "
              f"body {len(out)} chars (budget {budget})")


if __name__ == "__main__":
    main()
