#!/usr/bin/env bash
# Build manifest.json for a MIDI folder and upload that JSON only.
#
# The landing bucket does not list its keys to the browser. Pianoroll
# (models/gnl/Code Examples/Extensions Examples/sound/Pianoroll.nlogox)
# fetches assets/<folder>/manifest.json. This script reads the keys with
# the AWS CLI and uploads the list. It does not upload MIDI files.
#
#   scripts/upload-midi-manifest.sh pianorolls
#   scripts/upload-midi-manifest.sh midifiles
#
# That lists the folder, rewrites assets/midi/<folder>/manifest.json,
# then runs:
#
#   aws --profile gonetlogo s3 cp assets/midi/<folder>/manifest.json \
#     s3://sapienexmachina-landing-457504029722/assets/<folder>/manifest.json \
#     --content-type application/json \
#     --cache-control 'public, max-age=300'
#
# --no-list uploads the manifest already in the repo. That starter list
# is only the names known without a bucket listing. --no-upload writes
# the file and does not call s3 cp.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
bucket=s3://sapienexmachina-landing-457504029722
profile=gonetlogo

folder=${1:-}
if [[ "$folder" != "pianorolls" && "$folder" != "midifiles" ]]; then
  echo "usage: scripts/upload-midi-manifest.sh pianorolls|midifiles [--no-list] [--no-upload]" >&2
  exit 1
fi
shift || true

list=1
upload=1
for arg in "$@"; do
  case "$arg" in
    --no-list) list=0 ;;
    --no-upload) upload=0 ;;
    *)
      echo "upload-midi-manifest.sh: unknown option $arg" >&2
      exit 1
      ;;
  esac
done

dest="$root/assets/midi/$folder/manifest.json"
mkdir -p "$(dirname "$dest")"

if [[ "$list" -eq 1 ]]; then
  tmp=$(mktemp)
  trap 'rm -f "$tmp"' EXIT
  aws --profile "$profile" s3 ls "$bucket/assets/$folder/" | while read -r _date _time _size name; do
    case "$name" in
      *.mid|*.MID) printf '%s\n' "$name" ;;
    esac
  done > "$tmp"
  python3 - "$tmp" "$dest" << 'PY'
import json, sys
names = []
seen = set()
for line in open(sys.argv[1], encoding="utf-8"):
    name = line.rstrip("\n")
    if not name or name in seen:
        continue
    seen.add(name)
    names.append(name)
names.sort()
if not names:
    raise SystemExit("no .mid keys listed; refusing to write an empty manifest")
with open(sys.argv[2], "w", encoding="utf-8") as out:
    json.dump({"files": names}, out, indent=2)
    out.write("\n")
print(f"wrote {len(names)} names to {sys.argv[2]}")
PY
fi

if [[ ! -f "$dest" ]]; then
  echo "upload-midi-manifest.sh: $dest does not exist" >&2
  exit 1
fi

if [[ "$upload" -eq 1 ]]; then
  aws --profile "$profile" s3 cp "$dest" "$bucket/assets/$folder/manifest.json" \
    --content-type application/json \
    --cache-control 'public, max-age=300'
  echo "uploaded $dest to $bucket/assets/$folder/manifest.json"
else
  echo "not uploaded (--no-upload): $dest"
fi
