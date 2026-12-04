#!/usr/bin/env bash
# Build manifest.json for a Pianoroll MIDI group and upload that JSON only.
#
# The landing bucket does not list its keys to the browser. Pianoroll
# (models/gnl/Pianoroll.nlogox)
# fetches assets/midi/<group>/manifest.json. This script reads the keys
# with the AWS CLI and uploads the list. It does not upload MIDI files.
#
# The group is the directory name, not the chooser label:
#
#   scripts/upload-midi-manifest.sh foxtrot
#   scripts/upload-midi-manifest.sh jazz
#   scripts/upload-midi-manifest.sh ragtime
#   scripts/upload-midi-manifest.sh blues
#   scripts/upload-midi-manifest.sh joplin
#   scripts/upload-midi-manifest.sh unclassified
#
# That lists s3://sapienexmachina-landing-457504029722/assets/midi/<group>/,
# rewrites assets/midi/<group>/manifest.json, then runs:
#
#   aws --profile gonetlogo s3 cp assets/midi/<group>/manifest.json \
#     s3://sapienexmachina-landing-457504029722/assets/midi/<group>/manifest.json \
#     --content-type application/json \
#     --cache-control 'public, max-age=300'
#
# --no-list uploads the manifest already in the repo. --no-upload writes
# the file and does not call s3 cp.
#
# After the group file list, the top-level menu assets/midi/manifest.json
# is rebuilt from the bucket's group folders. Labels already in that
# file are kept. A new folder's label is its slug. AWS_PROFILE overrides
# the profile. When AWS_PROFILE is unset, the profile stays gonetlogo.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
bucket=s3://sapienexmachina-landing-457504029722
# Unset AWS_PROFILE keeps the historical gonetlogo profile. An empty
# AWS_PROFILE uses the default credential chain.
profile=${AWS_PROFILE-gonetlogo}

aws_cli() {
  if [[ -n "$profile" ]]; then
    command aws --profile "$profile" "$@"
  else
    command aws "$@"
  fi
}

folder=${1:-}
case "$folder" in
  foxtrot|jazz|ragtime|blues|joplin|unclassified) ;;
  *)
    echo "usage: scripts/upload-midi-manifest.sh foxtrot|jazz|ragtime|blues|joplin|unclassified [--no-list] [--no-upload]" >&2
    exit 1
    ;;
esac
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
  aws_cli s3 ls "$bucket/assets/midi/$folder/" | while read -r _date _time _size name; do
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
  aws_cli s3 cp "$dest" "$bucket/assets/midi/$folder/manifest.json" \
    --content-type application/json \
    --cache-control 'public, max-age=300'
  echo "uploaded $dest to $bucket/assets/midi/$folder/manifest.json"
else
  echo "not uploaded (--no-upload): $dest"
fi

# Refresh the top-level menu. Labels already in assets/midi/manifest.json
# stay. A new bucket folder gets its slug as the label. With --no-list
# the named group is added if it is missing, and other groups stay.
groups="$root/assets/midi/manifest.json"
mkdir -p "$(dirname "$groups")"
if [[ "$list" -eq 1 ]]; then
  prefixes=$(mktemp)
  slugs=$(mktemp)
  aws_cli s3api list-objects-v2 --bucket sapienexmachina-landing-457504029722 \
    --prefix "assets/midi/" --delimiter "/" --output json > "$prefixes"
  python3 "$root/scripts/midi_groups.py" prefixes "$prefixes" > "$slugs"
  python3 "$root/scripts/midi_groups.py" merge "$slugs" "$groups" "$groups"
  rm -f "$prefixes" "$slugs"
else
  python3 "$root/scripts/midi_groups.py" ensure-slug "$folder" "$groups" "$groups"
fi
if [[ "$upload" -eq 1 ]]; then
  aws_cli s3 cp "$groups" "$bucket/assets/midi/manifest.json" \
    --content-type application/json \
    --cache-control 'public, max-age=300'
  echo "uploaded $groups to $bucket/assets/midi/manifest.json"
else
  echo "not uploaded (--no-upload): $groups"
fi
