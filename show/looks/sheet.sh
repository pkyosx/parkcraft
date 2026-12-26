#!/bin/sh
# Usage: ./looks/sheet.sh <parts|crowd|scene> <out.png> [seed]   (from show/)
set -e
work=$(mktemp -d)
nice -n 19 npx esbuild looks/sheet.tsx --bundle --platform=node --format=cjs --log-level=warning --outfile="$work/sheet.js"
nice -n 19 node "$work/sheet.js" "$1" "$work/sheet.html" "${3:-1}"
nice -n 19 uv run -q --with playwright==1.61.0 python - "$work/sheet.html" "$2" <<'P'
import sys
from playwright.sync_api import sync_playwright
with sync_playwright() as p:
    b = p.chromium.launch(); page = b.new_page(viewport={"width": 2000, "height": 1130})
    page.goto("file://" + sys.argv[1]); page.locator("svg").first.screenshot(path=sys.argv[2]); b.close()
P
