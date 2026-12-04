#!/usr/bin/env python3
"""Build assets/midi/manifest.json from bucket group folders.

The menu order is the order already in the manifest. A folder that is
new in the bucket is appended, sorted, with the label set to the slug.
A folder that is gone is dropped. Labels already in the manifest stay.

  midi_groups.py prefixes listing.json
  midi_groups.py merge slugs.txt existing.json out.json
  midi_groups.py ensure-slug foxtrot existing.json out.json
"""

import json
import sys


def load_existing(path):
    try:
        with open(path, encoding="utf-8") as fh:
            data = json.load(fh)
    except (OSError, json.JSONDecodeError):
        return []
    rows = []
    for group in data.get("groups") or []:
        if not isinstance(group, dict):
            continue
        slug = str(group.get("slug") or "").strip()
        label = str(group.get("label") or "").strip()
        if slug and label:
            rows.append((slug, label))
    return rows


def write_manifest(path, rows):
    doc = {"groups": [{"slug": slug, "label": label} for slug, label in rows]}
    with open(path, "w", encoding="utf-8") as fh:
        json.dump(doc, fh, indent=2)
        fh.write("\n")
    print(f"wrote {len(rows)} groups to {path}")


def merge(slugs, existing):
    wanted = []
    seen = set()
    for slug in slugs:
        slug = slug.strip()
        if not slug or slug in seen or slug == "sha256" or "/" in slug or ".." in slug:
            continue
        seen.add(slug)
        wanted.append(slug)
    wanted_set = set(wanted)
    labels = {slug: label for slug, label in existing}
    out = []
    used = set()
    for slug, label in existing:
        if slug in wanted_set and slug not in used:
            out.append((slug, label))
            used.add(slug)
    for slug in sorted(wanted):
        if slug not in used:
            out.append((slug, labels.get(slug, slug)))
            used.add(slug)
    return out


def main(argv):
    if len(argv) < 2:
        raise SystemExit("usage: midi_groups.py prefixes|merge|ensure-slug ...")
    cmd = argv[1]
    if cmd == "prefixes":
        with open(argv[2], encoding="utf-8") as fh:
            data = json.load(fh)
        for item in data.get("CommonPrefixes") or []:
            prefix = str(item.get("Prefix") or "")
            parts = prefix.strip("/").split("/")
            if len(parts) != 3 or parts[0] != "assets" or parts[1] != "midi":
                continue
            slug = parts[2]
            if slug and slug != "sha256" and "/" not in slug and ".." not in slug:
                print(slug)
        return
    if cmd == "merge":
        slugs_path, existing, out = argv[2], argv[3], argv[4]
        with open(slugs_path, encoding="utf-8") as fh:
            slugs = [line.strip() for line in fh if line.strip()]
        write_manifest(out, merge(slugs, load_existing(existing)))
        return
    if cmd == "ensure-slug":
        slug, existing, out = argv[2], argv[3], argv[4]
        rows = load_existing(existing)
        if not any(got == slug for got, _label in rows):
            rows.append((slug, slug))
        write_manifest(out, rows)
        return
    raise SystemExit(f"unknown command {cmd}")


if __name__ == "__main__":
    main(sys.argv)
