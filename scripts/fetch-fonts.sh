#!/usr/bin/env bash
# Downloads the fonts of SPEC 4.3 and their OFL licenses into web/fonts/,
# from the official Google Fonts repository. Rebuild afterwards (make build).
set -euo pipefail

base=https://raw.githubusercontent.com/google/fonts/main/ofl
dest="$(cd "$(dirname "$0")/.." && pwd)/web/fonts"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

get() { curl -fsS --retry 2 -o "$tmp/$2" "$base/$1"; }

get poiretone/PoiretOne-Regular.ttf      PoiretOne-Regular.ttf
get poiretone/OFL.txt                    OFL-PoiretOne.txt
get 'josefinsans/JosefinSans%5Bwght%5D.ttf'     JosefinSans.ttf
get josefinsans/OFL.txt                  OFL-JosefinSans.txt
get 'jetbrainsmono/JetBrainsMono%5Bwght%5D.ttf' JetBrainsMono.ttf
get jetbrainsmono/OFL.txt                OFL-JetBrainsMono.txt

# Nothing is replaced unless every download worked.
mv "$tmp"/* "$dest"/
echo "Fonts saved to $dest"
