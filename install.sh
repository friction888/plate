#!/bin/sh
# Puts Plate in the app menu. In the source folder it builds Plate first; in an unpacked release it uses the
# ready-made program next to it. Run it again to update.
set -e
cd "$(dirname "$0")"
if [ -f main.go ]; then
  WAILS=$(command -v wails || echo ~/go/bin/wails)
  "$WAILS" build
  BIN=build/bin/plate
else
  BIN=./plate
fi
mkdir -p ~/.local/bin ~/.local/share/applications ~/.local/share/icons/hicolor/scalable/apps
install -m 755 "$BIN" ~/.local/bin/plate # install replaces the file, so it works while Plate is open
cp icon.svg ~/.local/share/icons/hicolor/scalable/apps/plate.svg
cat > ~/.local/share/applications/plate.desktop <<EOF
[Desktop Entry]
Type=Application
Name=Plate
Comment=What waits on you
Exec=$HOME/.local/bin/plate
Icon=plate
Categories=Utility;
StartupWMClass=plate
EOF
update-desktop-database ~/.local/share/applications 2>/dev/null || true
kbuildsycoca6 2>/dev/null || true # tells KDE's menu about the new entry right away
echo "Plate is in the app menu."
