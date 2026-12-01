#!/usr/bin/env bash
# Upload the FluidR3 GM sample banks to the landing-site CDN.
#
# Produce the files first (they are not committed):
#
#   python3 frontend/scripts/extract-soundfont.py /path/to/FluidR3_GM.sf2 build/soundfont/v1
#
# That writes 0.gms–127.gms, drums.gms, NOTICE, and manifest.json.
# FluidR3_GM.sf2 is the file from Debian fluid-soundfont-gm 3.1-6
# (MIT, Frank Wen). See THIRD_PARTY.md.
#
# The landing bucket serves this prefix at
# https://app.sapienexmachina.si/assets/soundfont/v1/
# with CORS allowing https://gonetlogo.app.sapienexmachina.si.
# Cache-Control is immutable because the v1 path changes when the bytes do.
#
#   scripts/upload-soundfont.sh [build/soundfont/v1]
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
src=${1:-"$root/build/soundfont/v1"}
dest=s3://sapienexmachina-landing-457504029722/assets/soundfont/v1/
cache='public, max-age=31536000, immutable'

if [[ ! -f "$src/0.gms" || ! -f "$src/drums.gms" || ! -f "$src/NOTICE" ]]; then
  echo "upload-soundfont.sh: $src is missing 0.gms, drums.gms, or NOTICE" >&2
  echo "generate it with frontend/scripts/extract-soundfont.py" >&2
  exit 1
fi

aws s3 sync "$src" "$dest" \
  --exclude '*' --include '*.gms' \
  --content-type application/octet-stream \
  --cache-control "$cache"

aws s3 cp "$src/NOTICE" "${dest}NOTICE" \
  --content-type 'text/plain; charset=utf-8' \
  --cache-control "$cache"

if [[ -f "$src/manifest.json" ]]; then
  aws s3 cp "$src/manifest.json" "${dest}manifest.json" \
    --content-type application/json \
    --cache-control "$cache"
fi

echo "uploaded $src to $dest"
