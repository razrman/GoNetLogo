#!/usr/bin/env bash
# Upload models/gnl, models/library, root model files, and companion
# assets to the landing bucket, and write assets/models/manifest.json.
#
# The app loads that manifest from
# https://app.sapienexmachina.si/assets/models/manifest.json
# and each file from models/sha256/<sha256> (long cache) or
# models/<relative path> (short cache). CloudFront's cache policy
# ignores query strings, so the hash is in the object key.
#
#   AWS_PROFILE=gonetlogo scripts/sync-models.sh
#   scripts/sync-models.sh --no-upload
#   scripts/sync-models.sh --dry-run
#
# AWS_PROFILE is optional. When it is unset, the AWS CLI uses its
# default credential chain (which is what GitHub OIDC provides).
# MODELS_BUCKET defaults to sapienexmachina-landing-457504029722.
# MODELS_PREFIX defaults to assets/models.
#
# Repo files win. A path present in the previous bucket manifest and
# absent from the repo is deleted. Immutable sha256 objects are left
# in place. assets/midi and assets/soundfont are not touched.
# An empty local tree refuses to upload, so a bad checkout cannot
# wipe the catalog.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
bucket=${MODELS_BUCKET:-sapienexmachina-landing-457504029722}
bucket=${bucket#s3://}
prefix=${MODELS_PREFIX:-assets/models}
prefix=${prefix#/}
prefix=${prefix%/}

upload=1
dry=0
for arg in "$@"; do
  case "$arg" in
    --no-upload) upload=0 ;;
    --dry-run) dry=1 ;;
    -h|--help)
      sed -n '2,28p' "$0"
      exit 0
      ;;
    *)
      echo "sync-models.sh: unknown option $arg" >&2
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

manifest="$root/assets/models/manifest.json"
mkdir -p "$(dirname "$manifest")"
plan=$(mktemp)
remote=$(mktemp)
trap 'rm -f "$plan" "$remote"' EXIT

if [[ "$upload" -eq 1 || "$dry" -eq 1 ]]; then
  if ! aws_cli s3 cp "s3://$bucket/$prefix/manifest.json" "$remote" >/dev/null 2>&1; then
    printf '%s\n' '{"files":[]}' > "$remote"
  fi
else
  printf '%s\n' '{"files":[]}' > "$remote"
fi

python3 - "$root" "$manifest" "$plan" "$remote" << 'PY'
import hashlib, json, os, sys

root, manifest_path, plan_path, remote_path = sys.argv[1:5]
models = os.path.join(root, "models")
skip_ext = {".go", ".md"}
model_ext = {".nlogo", ".nlogox", ".nlogo3d", ".nlogox3d"}
types = {
    ".nlogo": "text/plain; charset=utf-8",
    ".nlogox": "application/xml; charset=utf-8",
    ".nlogo3d": "text/plain; charset=utf-8",
    ".nlogox3d": "application/xml; charset=utf-8",
    ".nls": "text/plain; charset=utf-8",
    ".nlm": "application/octet-stream",
    ".png": "image/png",
    ".jpg": "image/jpeg",
    ".jpeg": "image/jpeg",
    ".gif": "image/gif",
    ".webp": "image/webp",
    ".bmp": "image/bmp",
    ".csv": "text/csv; charset=utf-8",
    ".txt": "text/plain; charset=utf-8",
    ".json": "application/json",
}

def include(rel):
    rel = rel.replace("\\", "/").lstrip("/")
    if not rel or rel.startswith("../") or "/../" in f"/{rel}/" or rel.startswith("."):
        return False
    parts = rel.split("/")
    if any(part in ("", ".", "..") or part.startswith(".") for part in parts):
        return False
    base = parts[-1]
    ext = os.path.splitext(base)[1].lower()
    if ext in skip_ext:
        return False
    if len(parts) == 1 and ext not in model_ext:
        return False
    return True

found = []
for top in ("gnl", "library"):
    base = os.path.join(models, top)
    if not os.path.isdir(base):
        continue
    for dirpath, dirnames, filenames in os.walk(base):
        dirnames[:] = [d for d in dirnames if not d.startswith(".")]
        for name in filenames:
            full = os.path.join(dirpath, name)
            rel = os.path.relpath(full, models).replace(os.sep, "/")
            if include(rel) and os.path.isfile(full):
                found.append((rel, full))
for name in sorted(os.listdir(models)):
    full = os.path.join(models, name)
    if os.path.isfile(full) and include(name):
        found.append((name, full))

found.sort()
files = []
local_by_path = {}
for rel, full in found:
    data = open(full, "rb").read()
    if len(data) > 32 * 1024 * 1024:
        raise SystemExit(f"{rel} is larger than 32 MiB; refusing to publish it")
    digest = hashlib.sha256(data).hexdigest()
    ext = os.path.splitext(rel)[1].lower()
    item = {
        "path": rel,
        "sha256": digest,
        "size": len(data),
        "local": full,
        "content_type": types.get(ext, "application/octet-stream"),
    }
    files.append(item)
    local_by_path[rel] = item

if not files:
    raise SystemExit("no model files found; refusing to write an empty manifest")

canon = [{"path": f["path"], "sha256": f["sha256"], "size": f["size"]} for f in files]
version = hashlib.sha256(json.dumps(canon, separators=(",", ":")).encode()).hexdigest()
doc = {"version": version, "files": canon}
with open(manifest_path, "w", encoding="utf-8") as fh:
    json.dump(doc, fh, indent=2)
    fh.write("\n")

remote_files = {}
try:
    remote = json.load(open(remote_path, encoding="utf-8"))
    for item in remote.get("files") or []:
        path = str(item.get("path") or "")
        if path:
            remote_files[path] = str(item.get("sha256") or "")
except (OSError, json.JSONDecodeError):
    remote_files = {}

upload = []
for rel, item in local_by_path.items():
    if remote_files.get(rel) != item["sha256"]:
        upload.append(item)
delete = sorted(path for path in remote_files if path not in local_by_path)
with open(plan_path, "w", encoding="utf-8") as fh:
    json.dump({"upload": upload, "delete": delete, "version": version, "count": len(files)}, fh)
print(f"wrote {len(files)} files to {manifest_path}; {len(upload)} to upload, {len(delete)} to delete")
PY

if [[ "$upload" -eq 0 && "$dry" -eq 0 ]]; then
  echo "not uploaded (--no-upload): $manifest"
  exit 0
fi

python3 - "$plan" "$bucket" "$prefix" "$dry" << 'PY'
import json, os, shlex, subprocess, sys
plan_path, bucket, prefix, dry = sys.argv[1:5]
plan = json.load(open(plan_path, encoding="utf-8"))
dry = dry == "1"
aws = ["aws"]
profile = os.environ.get("AWS_PROFILE", "")
if profile:
    aws.extend(["--profile", profile])

def run(args):
    print(" ".join(shlex.quote(a) for a in args))
    if dry:
        return
    subprocess.check_call(args)

for item in plan["upload"]:
    rel = item["path"]
    if rel.startswith("/") or ".." in rel.split("/"):
        raise SystemExit(f"refusing to upload {rel}")
    digest = item["sha256"]
    run(aws + [
        "s3", "cp", item["local"], f"s3://{bucket}/{prefix}/sha256/{digest}",
        "--content-type", "application/octet-stream",
        "--cache-control", "public, max-age=31536000, immutable",
    ])
    run(aws + [
        "s3", "cp", item["local"], f"s3://{bucket}/{prefix}/{rel}",
        "--content-type", item["content_type"],
        "--cache-control", "public, max-age=300",
    ])

for rel in plan["delete"]:
    if rel.startswith("/") or ".." in rel.split("/"):
        raise SystemExit(f"refusing to delete {rel}")
    run(aws + ["s3", "rm", f"s3://{bucket}/{prefix}/{rel}"])
PY

if [[ "$dry" -eq 1 ]]; then
  echo "dry-run: would upload $manifest to s3://$bucket/$prefix/manifest.json"
else
  aws_cli s3 cp "$manifest" "s3://$bucket/$prefix/manifest.json" \
    --content-type application/json \
    --cache-control 'public, max-age=60'
  echo "uploaded $manifest to s3://$bucket/$prefix/manifest.json"
fi

# MIDI manifests live next to the .mid objects. Upload the JSON only.
# Do not delete bucket keys that are not in the repo: the rolls themselves
# are not committed.
if [[ -d "$root/assets/midi" ]]; then
  while IFS= read -r file; do
    rel=${file#"$root/"}
    if [[ "$dry" -eq 1 ]]; then
      echo "dry-run: would upload $rel"
      continue
    fi
    aws_cli s3 cp "$file" "s3://$bucket/$rel" \
      --content-type application/json \
      --cache-control 'public, max-age=300'
  done < <(find "$root/assets/midi" -name manifest.json -type f | sort)
fi
