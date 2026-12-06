#!/usr/bin/env bash
# Rebuild manifests from the landing bucket, then optionally copy the
# bucket's GoNetLogo models back into the repo.
#
# The bucket is the source of truth for this run. It does not push
# to git.
#
#   AWS_PROFILE=gonetlogo scripts/reindex-bucket.sh
#   scripts/reindex-bucket.sh --no-upload
#   scripts/reindex-bucket.sh --apply-repo
#
# Manifests are always rewritten in the working tree
# (assets/models/manifest.json and assets/midi/*/manifest.json).
# --apply-repo also copies assets/models/gnl into models/gnl.
# models/library is never written. An empty gnl prefix leaves the
# repo's models/gnl alone instead of deleting it.
#
# This script does not add, remove, or upload .mid files. assets/midi/
# in git is a mirror of the bucket; refresh it separately with
#   AWS_PROFILE=gonetlogo aws s3 sync s3://$bucket/assets/midi/ assets/midi/
# and commit the result. The Reindex models workflow does not change git.
#
# AWS_PROFILE is optional. MODELS_BUCKET defaults to
# sapienexmachina-landing-457504029722.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
bucket=${MODELS_BUCKET:-sapienexmachina-landing-457504029722}
bucket=${bucket#s3://}
prefix=${MODELS_PREFIX:-assets/models}
prefix=${prefix#/}
prefix=${prefix%/}

upload=1
apply=0
for arg in "$@"; do
  case "$arg" in
    --no-upload) upload=0 ;;
    --apply-repo) apply=1 ;;
    -h|--help)
      sed -n '2,24p' "$0"
      exit 0
      ;;
    *)
      echo "reindex-bucket.sh: unknown option $arg" >&2
      exit 1
      ;;
  esac
done

export AWS_DEFAULT_REGION="${AWS_DEFAULT_REGION:-us-west-2}"
export AWS_REGION="${AWS_REGION:-$AWS_DEFAULT_REGION}"
export AWS_PAGER=""
export PYTHONUNBUFFERED=1

aws_cli() {
  if [[ -n "${AWS_PROFILE:-}" ]]; then
    command aws --profile "$AWS_PROFILE" "$@"
  else
    command aws "$@"
  fi
}

# list-objects-v2 --output json is auto-paginated. Some CLI versions emit
# one JSON document per page. Rewrite the file as a single document so
# later json.load calls see every Contents and CommonPrefixes entry.
merge_list_pages() {
  python3 - "$1" << 'PY'
import json, sys
path = sys.argv[1]
with open(path, encoding="utf-8") as fh:
    text = fh.read()
dec = json.JSONDecoder()
idx = 0
n = len(text)
contents = []
common = []
seen_keys = set()
seen_prefixes = set()
found = False
while idx < n:
    while idx < n and text[idx].isspace():
        idx += 1
    if idx >= n:
        break
    value, idx = dec.raw_decode(text, idx)
    found = True
    if not isinstance(value, dict):
        continue
    for item in value.get("Contents") or []:
        if isinstance(item, dict):
            key = str(item.get("Key") or "")
            row = item
        else:
            key = str(item or "")
            row = {"Key": key}
        if key and key in seen_keys:
            continue
        if key:
            seen_keys.add(key)
        contents.append(row)
    for item in value.get("CommonPrefixes") or []:
        if not isinstance(item, dict):
            continue
        prefix = str(item.get("Prefix") or "")
        if not prefix or prefix in seen_prefixes:
            continue
        seen_prefixes.add(prefix)
        common.append(item)
if not found:
    raise SystemExit(f"list-objects-v2 returned no JSON: {path}")
with open(path, "w", encoding="utf-8") as fh:
    json.dump({"Contents": contents, "CommonPrefixes": common}, fh)
PY
}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

echo "downloading s3://$bucket/$prefix/ (excluding sha256 objects)"
aws_cli s3 sync "s3://$bucket/$prefix/" "$work/models" \
  --exclude "sha256/*" \
  --exclude "manifest.json"

count=$(find "$work/models" -type f | wc -l | tr -d ' ')
if [[ "$count" -eq 0 ]]; then
  echo "reindex-bucket.sh: no files under s3://$bucket/$prefix/; refusing to publish an empty catalog" >&2
  exit 1
fi

echo "hashing model files"
python3 - "$work/models" "$root/assets/models/manifest.json" "$work/plan.json" << 'PY'
import hashlib, json, os, sys
src, manifest_path, plan_path = sys.argv[1:4]
files = []
for dirpath, dirnames, filenames in os.walk(src):
    dirnames[:] = [d for d in dirnames if d != "sha256" and not d.startswith(".")]
    for name in filenames:
        if name == "manifest.json" or name.startswith("."):
            continue
        full = os.path.join(dirpath, name)
        rel = os.path.relpath(full, src).replace(os.sep, "/")
        parts = rel.split("/")
        if any(part in ("", ".", "..") for part in parts):
            continue
        data = open(full, "rb").read()
        files.append({
            "path": rel,
            "sha256": hashlib.sha256(data).hexdigest(),
            "size": len(data),
            "local": full,
        })
files.sort(key=lambda item: item["path"])
if not files:
    raise SystemExit("no files to index")
canon = [{"path": f["path"], "sha256": f["sha256"], "size": f["size"]} for f in files]
version = hashlib.sha256(json.dumps(canon, separators=(",", ":")).encode()).hexdigest()
os.makedirs(os.path.dirname(manifest_path), exist_ok=True)
with open(manifest_path, "w", encoding="utf-8") as fh:
    json.dump({"version": version, "files": canon}, fh, indent=2)
    fh.write("\n")
with open(plan_path, "w", encoding="utf-8") as fh:
    json.dump(files, fh)
print(f"indexed {len(files)} files as {version[:12]}")
PY

if [[ "$upload" -eq 1 ]]; then
  echo "listing s3://$bucket/$prefix/sha256/"
  python3 - "$work/plan.json" "$bucket" "$prefix" << 'PY'
import json, os, subprocess, sys
plan_path, bucket, prefix = sys.argv[1:4]
with open(plan_path, encoding="utf-8") as fh:
    files = json.load(fh)
aws = ["aws"]
profile = os.environ.get("AWS_PROFILE", "")
if profile:
    aws += ["--profile", profile]

# One list. The CLI auto-paginates; stdout may be a single JSON document
# or one document per page. Read every page before choosing uploads.
listed = subprocess.check_output(aws + [
    "s3api", "list-objects-v2",
    "--bucket", bucket,
    "--prefix", f"{prefix}/sha256/",
    "--output", "json",
], text=True)
dec = json.JSONDecoder()
idx = 0
n = len(listed)
pages = []
while idx < n:
    while idx < n and listed[idx].isspace():
        idx += 1
    if idx >= n:
        break
    value, idx = dec.raw_decode(listed, idx)
    pages.append(value)
if not pages:
    raise SystemExit("list-objects-v2 returned no JSON for the sha256 prefix")

marker = f"{prefix}/sha256/"
existing = set()
for page in pages:
    keys = []
    if page is None:
        continue
    if isinstance(page, dict):
        for item in page.get("Contents") or []:
            if isinstance(item, dict):
                keys.append(str(item.get("Key") or ""))
            elif item:
                keys.append(str(item))
    elif isinstance(page, list):
        for item in page:
            if isinstance(item, str):
                keys.append(item)
            elif isinstance(item, dict) and item.get("Key"):
                keys.append(str(item["Key"]))
    elif isinstance(page, str):
        keys.append(page)
    for key in keys:
        if not key.startswith(marker):
            continue
        digest = key[len(marker):]
        if digest and "/" not in digest:
            existing.add(digest)

missing = []
seen = set()
for item in files:
    digest = item["sha256"]
    if digest in existing or digest in seen:
        continue
    seen.add(digest)
    missing.append(item)

total = len(missing)
print(f"sha256 hashes existing: {len(existing)}", flush=True)
print(f"sha256 hashes missing: {total}", flush=True)
for index, item in enumerate(missing, 1):
    key = f"{prefix}/sha256/{item['sha256']}"
    print(f"uploading s3://{bucket}/{key} ({index}/{total})", flush=True)
    subprocess.check_call(aws + [
        "s3", "cp", item["local"], f"s3://{bucket}/{key}",
        "--content-type", "application/octet-stream",
        "--cache-control", "public, max-age=31536000, immutable",
    ])
print(f"sha256 backfill done: uploaded {total}, {len(existing)} already present", flush=True)
PY
  echo "uploading s3://$bucket/$prefix/manifest.json"
  aws_cli s3 cp "$root/assets/models/manifest.json" "s3://$bucket/$prefix/manifest.json" \
    --content-type application/json \
    --cache-control 'public, max-age=60'
  echo "uploaded s3://$bucket/$prefix/manifest.json"
fi

echo "refreshing MIDI group manifests"
mkdir -p "$work/midi"
echo "listing s3://$bucket/assets/midi/"
aws_cli s3api list-objects-v2 --bucket "$bucket" --prefix "assets/midi/" --delimiter "/" --output json > "$work/prefixes.json"
merge_list_pages "$work/prefixes.json"
python3 "$root/scripts/midi_groups.py" prefixes "$work/prefixes.json" > "$work/slugs.txt"
while IFS= read -r slug; do
  [[ -n "$slug" ]] || continue
  mkdir -p "$root/assets/midi/$slug" "$work/midi/$slug"
  echo "listing s3://$bucket/assets/midi/$slug/"
  aws_cli s3api list-objects-v2 --bucket "$bucket" --prefix "assets/midi/$slug/" --output json > "$work/midi/$slug/list.json"
  merge_list_pages "$work/midi/$slug/list.json"
  python3 - "$work/midi/$slug/list.json" "$root/assets/midi/$slug/manifest.json" "$slug" << 'PY'
import json, sys
listing, dest, slug = sys.argv[1:4]
data = json.load(open(listing, encoding="utf-8"))
names = []
prefix = f"assets/midi/{slug}/"
for item in data.get("Contents") or []:
    key = str(item.get("Key") or "")
    if not key.startswith(prefix):
        continue
    name = key[len(prefix):]
    if "/" in name or name == "manifest.json":
        continue
    if name.lower().endswith(".mid"):
        names.append(name)
names = sorted(set(names))
with open(dest, "w", encoding="utf-8") as fh:
    json.dump({"files": names}, fh, indent=2)
    fh.write("\n")
print(f"{slug}: {len(names)} files")
PY
  if [[ "$upload" -eq 1 ]]; then
    echo "uploading s3://$bucket/assets/midi/$slug/manifest.json"
    aws_cli s3 cp "$root/assets/midi/$slug/manifest.json" "s3://$bucket/assets/midi/$slug/manifest.json" \
      --content-type application/json \
      --cache-control 'public, max-age=300'
  fi
done < "$work/slugs.txt"

if [[ -s "$work/slugs.txt" ]]; then
  echo "updating assets/midi/manifest.json"
  python3 "$root/scripts/midi_groups.py" merge "$work/slugs.txt" "$root/assets/midi/manifest.json" "$root/assets/midi/manifest.json"
  if [[ "$upload" -eq 1 ]]; then
    echo "uploading s3://$bucket/assets/midi/manifest.json"
    aws_cli s3 cp "$root/assets/midi/manifest.json" "s3://$bucket/assets/midi/manifest.json" \
      --content-type application/json \
      --cache-control 'public, max-age=300'
  fi
else
  echo "no MIDI group folders listed; leaving assets/midi/manifest.json unchanged"
fi

if [[ "$apply" -eq 1 ]]; then
  echo "applying s3://$bucket/$prefix/gnl to models/gnl"
  python3 - "$work/models/gnl" "$root/models/gnl" << 'PY'
import os, shutil, sys
src, dst = sys.argv[1:3]
if not os.path.isdir(src):
    print("bucket has no gnl prefix; leaving models/gnl alone")
    raise SystemExit(0)
files = []
for dirpath, dirnames, filenames in os.walk(src):
    dirnames[:] = [d for d in dirnames if not d.startswith(".")]
    for name in filenames:
        if name.startswith("."):
            continue
        full = os.path.join(dirpath, name)
        rel = os.path.relpath(full, src)
        files.append(rel)
if not files:
    print("bucket gnl prefix is empty; leaving models/gnl alone")
    raise SystemExit(0)
os.makedirs(dst, exist_ok=True)
keep = set()
for rel in files:
    target = os.path.join(dst, rel)
    os.makedirs(os.path.dirname(target), exist_ok=True)
    shutil.copy2(os.path.join(src, rel), target)
    keep.add(os.path.normpath(rel))
for dirpath, dirnames, filenames in os.walk(dst, topdown=False):
    for name in filenames:
        full = os.path.join(dirpath, name)
        rel = os.path.normpath(os.path.relpath(full, dst))
        if rel not in keep:
            os.remove(full)
            print(f"removed models/gnl/{rel.replace(os.sep, '/')}")
print(f"applied {len(files)} files to models/gnl")
PY
  echo "repo manifests updated; models/library was not touched"
fi
