#!/usr/bin/env bash
# Cr. Vanterion
set -e
cd "$(dirname "$0")"
WM="Cr. Vanterion"

add_header() {
  local f="$1" p="$2"
  grep -qF "$WM" "$f" 2>/dev/null && return 0
  { echo "${p} ${WM}"; cat "$f"; } > "$f.tmp" && mv "$f.tmp" "$f"
  echo "  [+] $f"
}

find . -type f -name '*.go' -not -path './.git/*' | while read -r f; do
  if grep -q '^//go:build' "$f"; then
    grep -qF "$WM" "$f" && continue
    awk -v wm="// Cr. Vanterion" 'NR==1 && /^\/\/go:build/ { print; print wm; next } { print }' "$f" > "$f.tmp" && mv "$f.tmp" "$f"
    echo "  [+] $f (build tag)"
  else
    add_header "$f" "//"
  fi
done
find . -type f \( -name '*.yml' -o -name '*.yaml' \) -not -path './.git/*' | while read -r f; do add_header "$f" "#"; done
find . -type f -name 'Dockerfile' -not -path './.git/*' | while read -r f; do add_header "$f" "#"; done
[ -f .gitignore ] && add_header .gitignore "#"
if [ -f README.md ] && ! grep -qF "$WM" README.md; then
  { echo ""; echo "---"; echo ""; echo "*© ${WM} — ddostool*"; } >> README.md
fi
echo "[+] Done."
