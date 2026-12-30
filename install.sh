#!/bin/sh
# Install the current build under the user's home, independent of the source tree.
set -eu
cd "$(dirname "$0")"
bin="$HOME/.local/bin"
data="${XDG_DATA_HOME:-$HOME/.local/share}"
apps="$data/applications"
id=local.DeskMate
mkdir -p "$bin" "$apps"
[ -x ./deskmate ] || go build -o deskmate .
stage=$(mktemp -d "$bin/.deskmate-XXXXXX")
trap 'rm -rf "$stage"' EXIT
install -m 755 ./deskmate "$stage/deskmate"
install -Dm644 deskmate.svg "$data/icons/hicolor/scalable/apps/$id.svg"
python3 - "$bin/deskmate" "$stage/$id.desktop" <<'PY'
from pathlib import Path
import sys
exe = sys.argv[1].replace('%', '%%')
for char in ('\\', '"', '$', chr(96)):
    exe = exe.replace(char, '\\'+char)
exe = exe.replace('\\', '\\\\')
template = Path('local.DeskMate.desktop').read_text()
Path(sys.argv[2]).write_text(template.replace('Exec=deskmate\n', 'Exec="'+exe+'"\n'))
PY
if command -v desktop-file-validate >/dev/null; then
    desktop-file-validate "$stage/$id.desktop"
fi
mv -f "$stage/deskmate" "$bin/deskmate"
install -m644 "$stage/$id.desktop" "$apps/.$id.new"
mv -f "$apps/.$id.new" "$apps/$id.desktop"
if command -v update-desktop-database >/dev/null; then update-desktop-database "$apps"; fi
if command -v gtk-update-icon-cache >/dev/null; then gtk-update-icon-cache -f -t "$data/icons/hicolor"; fi
"$bin/deskmate" --version
