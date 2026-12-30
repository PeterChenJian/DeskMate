#!/bin/sh
set -eu
cd "$(dirname "$0")"
bin="$HOME/.local/bin"
data="${XDG_DATA_HOME:-$HOME/.local/share}"
apps="$data/applications"
id=local.DeskMate.Preview
mkdir -p "$bin" "$apps"
stage=$(mktemp -d "$bin/.deskmate-XXXXXX")
trap 'rm -rf "$stage"' EXIT
CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags "-s -w -X main.updated=${DESKMATE_UPDATED:-$(date -Iseconds)}" -o "$stage/deskmate-preview" .
install -Dm644 deskmate.svg "$data/icons/hicolor/scalable/apps/$id.svg"
awk -v path="$bin/deskmate-preview" '
/^Exec=/ {
  gsub(/%/,"%%",path)
  gsub(/["`$]/,"\\\\\\&",path)
  print "Exec=\"" path "\""
  next
}
{print}' "$id.desktop" > "$stage/$id.desktop"
if command -v desktop-file-validate >/dev/null; then desktop-file-validate "$stage/$id.desktop"; fi
mv -f "$stage/deskmate-preview" "$bin/deskmate-preview"
install -m644 "$stage/$id.desktop" "$apps/$id.desktop"
if command -v update-desktop-database >/dev/null; then update-desktop-database "$apps"; fi
if command -v gtk-update-icon-cache >/dev/null; then gtk-update-icon-cache -f -t "$data/icons/hicolor"; fi
"$bin/deskmate-preview" --version
