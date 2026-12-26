"""Write finished runs of a local service as one Markdown report."""
import argparse
import json
from pathlib import Path
from urllib.request import urlopen

parser = argparse.ArgumentParser()
parser.add_argument("--port", type=int, default=18745)
parser.add_argument("output", type=Path)
parser.add_argument("runs", nargs="+")
args = parser.parse_args()


def read(path):
    with urlopen(f"http://127.0.0.1:{args.port}{path}", timeout=30) as response:
        return json.load(response)


styles = {(item["id"], item["version"]): item.get("style", "") for item in read("/api/avatars")["avatars"]}
out = ["# AI 腳本對戰結果", ""]
for name in args.runs:
    run = read(f"/api/runs/{name}")
    if run["status"] != "done":
        raise SystemExit(f"{name} is {run['status']}")
    result, hearts = run["result"], run["game"]["kind"] == "hearts"
    table = hearts or run["game"]["kind"] == "ninetynine"
    title = run["rules"]["title"]
    limits = run["limits"]
    out += [f"## {title}：{run['total']} 場（{name}）", "",
            f"每回合上限 {limits['steps']:,} 步、{limits['memory_bytes'] >> 20} MB。"
            + ("每副牌讓四支腳本輪流坐過四個座位，並逐副更換鄰座順序。分數是扣分，越低越好；同分時收下較多墩的人勝，再相同才並列，並列都算勝場。" if hearts else
               "每副牌讓四支腳本輪流坐過四個座位，並逐副更換鄰座順序。分數是撐過幾個人，贏家 3 分。" if table else
               f"每個開局雙方各執黑一次；前 {run.get('opening', 0)} 步由系統隨機下。分數是終局棋子數。"), "",
            f"| 腳本 | 打法 | 場數 | {'最低分場次' if hearts else '勝場' if table else '勝－和－負'} | 勝率 | 平均得分（95% 誤差） |", "|---|---|---|---|---|---|"]
    for s in result["standings"]:
        record = str(s["wins"]) if table else f"{s['wins']}－{s['draws']}－{s['losses']}"
        out.append(f"| {s['name']}（`{s['id']}` 第 {s['version']} 版） | {styles.get((s['id'], s['version']), '')} | {s['matches']} | {record} | "
                   f"{s['win_rate']:.1%} | {s['average_score']:.2f} ± {s['average_margin']:.2f} |")
    out += ["", "| 腳本 | 平均步數 | 最多步數 | 最多記憶體 | 超出運算 | 超出記憶體 | 出錯 | 被退回 | 隨機代選 |", "|---|---|---|---|---|---|---|---|---|"]
    for s in result["standings"]:
        out.append(f"| {s['name']} | {s['mean_steps']:,} | {s['most_steps']:,} | {s['most_memory_bytes'] / 1024:,.0f} KB | {s['over_steps']} | "
                   f"{s['over_memory']} | {s['errors']} | {s['refusals']} | {s['random_turns']} |")
    names = {s["id"]: s["name"] for s in result["standings"]}
    if result.get("pairs"):
        out += ["", "| 對戰 | 前者勝 | 和 | 後者勝 |", "|---|---|---|---|"]
        out += [f"| {names[p['a']]} 對 {names[p['b']]} | {p['wins']} | {p['draws']} | {p['losses']} |" for p in result["pairs"]]
    if difference := result.get("difference"):
        out += ["", f"新版減舊版：勝率 {difference['win_rate']:+.1%}，平均得分 {difference['average_score']:+.2f} ± {difference['average_margin']:.2f}；"
                f"{difference['matches']} 組相同牌局或開局中，{difference['changed_matches']} 組比分不同。"]
    out += ["", f"未完成而作廢的場次：{result['abandoned']}。", ""]
args.output.write_text("\n".join(out))
