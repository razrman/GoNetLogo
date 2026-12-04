#!/usr/bin/env bash
# Rebuild manifests from the landing bucket, then optionally copy the
# bucket's GoNetLogo models back into the repo.
#
# This is the reverse of scripts/sync-models.sh. The bucket is the
# source of truth for this run. It does not push to git.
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

aws_cli() {
  if [[ -n "${AWS_PROFILE:-}" ]]; then
    command aws --profile "$AWS_PROFILE" "$@"
  else
    command aws "$@"
  fi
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
  python3 - "$work/plan.json" "$bucket" "$prefix" << 'PY'
import json, os, subprocess, sys
plan_path, bucket, prefix = sys.argv[1:4]
files = json.load(open(plan_path, encoding="utf-8"))
aws = ["aws"]
profile = os.environ.get("AWS_PROFILE", "")
if profile:
    aws += ["--profile", profile]
for item in files:
    key = f"{prefix}/sha256/{item['sha256']}"
    head = subprocess.run(aws + ["s3api", "head-object", "--bucket", bucket, "--key", key],
                          stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    if head.returncode != 0:
        subprocess.check_call(aws + [
            "s3", "cp", item["local"], f"s3://{bucket}/{key}",
            "--content-type", "application/octet-stream",
            "--cache-control", "public, max-age=31536000, immutable",
        ])
PY
  aws_cli s3 cp "$root/assets/models/manifest.json" "s3://$bucket/$prefix/manifest.json" \
    --content-type application/json \
    --cache-control 'public, max-age=60'
  echo "uploaded s3://$bucket/$prefix/manifest.json"
fi

echo "refreshing MIDI group manifests"
mkdir -p "$work/midi"
aws_cli s3api list-objects-v2 --bucket "$bucket" --prefix "assets/midi/" --delimiter "/" --output json > "$work/prefixes.json"
python3 "$root/scripts/midi_groups.py" prefixes "$work/prefixes.json" > "$work/slugs.txt"
while IFS= read -r slug; do
  [[ -n "$slug" ]] || continue
  mkdir -p "$root/assets/midi/$slug" "$work/midi/$slug"
  aws_cli s3api list-objects-v2 --bucket "$bucket" --prefix "assets/midi/$slug/" --output json > "$work/midi/$slug/list.json"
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
    aws_cli s3 cp "$root/assets/midi/$slug/manifest.json" "s3://$bucket/assets/midi/$slug/manifest.json" \
      --content-type application/json \
      --cache-control 'public, max-age=300'
  fi
done < "$work/slugs.txt"

if [[ -s "$work/slugs.txt" ]]; then
  python3 "$root/scripts/midi_groups.py" merge "$work/slugs.txt" "$root/assets/midi/manifest.json" "$root/assets/midi/manifest.json"
  if [[ "$upload" -eq 1 ]]; then
    aws_cli s3 cp "$root/assets/midi/manifest.json" "s3://$bucket/assets/midi/manifest.json" \
      --content-type application/json \
      --cache-control 'public, max-age=300'
  fi
else
  echo "no MIDI group folders listed; leaving assets/midi/manifest.json unchanged"
fi

if [[ "$apply" -eq 1 ]]; then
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
