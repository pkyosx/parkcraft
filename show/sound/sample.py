"""Puts the sounds of sample.html into the page itself, so that it opens anywhere: python sample.py OUT.html [script to add]"""
import base64
import json
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
NAMES = ["waves", "birds", "crickets", "pier", "plaza", "step_wood", "step_stone", "boat_land", "drink"]
files = {name: base64.b64encode((HERE.parent.parent / "web/sounds" / f"{name}.mp3").read_bytes()).decode() for name in NAMES}
page = (HERE / "sample.html").read_text().replace("/*FILES*/{}", json.dumps(files))
if len(sys.argv) > 2:
    page = page.replace("<!--COMMENTS-->", Path(sys.argv[2]).read_text())
Path(sys.argv[1]).write_text(page)
