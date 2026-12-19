#!/usr/bin/env bash
# Cr. Vanterion
set -e
cd "$(dirname "$0")"
MSG="${1:-update}"
git init >/dev/null 2>&1 || true
git add -A
if git diff --cached --quiet; then echo "[!] nothing to commit"; exit 0; fi
git commit -m "$MSG"
if ! git remote | grep -q origin; then
  echo "[!] no remote — first push:"
  echo "    git remote add origin https://github.com/USER/REPO.git"
  echo "    git branch -M main"
  echo "    git push -u origin main"
  exit 0
fi
git push
echo "[+] pushed"
