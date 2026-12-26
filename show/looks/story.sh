#!/bin/sh
# Usage: ./looks/story.sh <folder> [stills]   (from show/): films the story on a desktop and a phone, or takes a few stills
set -e
nice -n 19 npx esbuild looks/story.tsx --bundle --minify '--define:process.env.NODE_ENV="production"' --log-level=warning --outfile="$1/story.js"
echo '<!doctype html><meta charset="utf-8"><style>body{margin:0;overflow:hidden}</style><body><script src="story.js"></script>' >"$1/story.html"
nice -n 19 uv run -q --with playwright==1.61.0 python - "$1" "$2" <<'P'
import sys
from playwright.sync_api import sync_playwright
at, stills = sys.argv[1], sys.argv[2]
with sync_playwright() as p:
    b = p.chromium.launch(); pages = []
    for name, w, h in (("desk", 1280, 800), ("phone", 390, 780)):
        if stills:
            g = b.new_page(viewport={"width": w, "height": h}); g.on("pageerror", lambda e: print("error", e))
            for t in (6, 9.2, 13.5, 18, 21, 25, 27): g.goto(f"file://{at}/story.html?t={t}"); g.wait_for_timeout(80); g.screenshot(path=f"{at}/{name}-{t}.png")
        else:
            c = b.new_context(viewport={"width": w, "height": h}, record_video_dir=f"{at}/{name}", record_video_size={"width": w, "height": h}, device_scale_factor=1)
            g = c.new_page(); g.goto(f"file://{at}/story.html"); pages.append((c, g.evaluate("length_s")))
    if pages: pages[0][0].pages[0].wait_for_timeout(int(max(s for _, s in pages) * 1000) + 500)
    for c, _ in pages: c.close()
    b.close()
P
