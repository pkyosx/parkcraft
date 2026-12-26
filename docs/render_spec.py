"""Write docs/輸入輸出規格-v1.md from the specs the server enforces."""
import json
from pathlib import Path

root = Path(__file__).resolve().parent.parent
TYPES = {"integer": "整數", "string": "文字", "array": "清單", "object": "物件", "boolean": "是／否"}
STAGES = {"opening": "開局", "middle": "中盤", "ending": "終局"}


def kind(schema):
    if "const" in schema:
        return f"固定是 `{json.dumps(schema['const'], ensure_ascii=False)}`"
    if "enum" in schema:
        return "、".join(f"`{json.dumps(item)}`" for item in schema["enum"])
    return TYPES.get(schema.get("type"), "")


def rows(schema, prefix=""):
    for name, item in schema.get("properties", {}).items():
        yield f"| `{prefix}{name}` | {kind(item)} | {item.get('description', '')} |"
        if name in ("state", "discs"):
            yield from rows(item, f"{prefix}{name}.")
        elif name == "players":
            yield from rows(item["items"], "players[].")


def line(value):
    return json.dumps(value, ensure_ascii=False)


out = ["# AI 輸入與輸出規格（第 1 版）", "",
       "這份文件由伺服器實際用來檢查的規格檔產生。腳本的 `play(view)` 收到「輸入」，回傳「輸出」。機器可讀的版本在 `GET /api/specs/<遊戲>`。"]
guide = json.loads((root / "specs" / "reversi.json").read_text())["script"]
out += ["", "## 怎麼寫腳本", ""] + [f"- {item}" for item in guide]
for name in ("reversi", "hearts", "ninetynine", "armies", "football"):
    spec = json.loads((root / "specs" / f"{name}.json").read_text())
    out += ["", f"## {spec['title']}（`{name}`）", "", "### 規則", ""] + [f"- {item}" for item in spec["rules"]]
    out += ["", "### 可見範圍", ""] + [f"- **{label}**：{spec['visibility'][key]}" for key, label in
                                       (("public", "所有人可見"), ("own_seat", "只有自己可見"), ("hidden", "不提供"))]
    out += ["", "### 輸入", "", "| 欄位 | 類型 | 意思 |", "|---|---|---|", *rows(spec["input_schema"])]
    out += ["", "### 輸出", ""]
    for option in spec["output_schema"]["oneOf"]:
        fields = "；".join(f"`{field}` {kind(item)}{'，' + item['description'] if 'description' in item else ''}"
                          for field, item in option["properties"].items())
        out.append(f"- {fields}")
    out += ["", "### 失敗處理", ""] + [f"- {item}" for item in spec["failure"]]
    for example in spec["examples"]:
        out += ["", f"### 範例：{STAGES[example['stage']]}", "", "輸入：", "", "```json", line(example["input"]), "```", "",
                "輸出：", "", "```json", line(example["output"]), "```"]
(root / "docs" / "輸入輸出規格-v1.md").write_text("\n".join(out) + "\n")
