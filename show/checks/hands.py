"""The sample hearts matches with hands, for check_hands.mjs."""
import json,re
from pathlib import Path
root=Path(__file__).resolve().parent.parent; G={p.stem:json.loads(p.read_text()) for p in sorted((root/"games").glob("hearts-*.json"))}
source=(root/"serve.py").read_text(); exec(source[source.index("def deal(m):"):source.index("\nfor m in G.values():\n    if m[\"game\"]==\"hearts\"")])
for m in G.values(): deal(m)
print(json.dumps({k:m["events"] for k,m in G.items()}))
