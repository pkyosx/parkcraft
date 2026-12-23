function clock(milliseconds) {
  const seconds = Math.ceil(Math.max(0, milliseconds) / 1000);
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
}

function drawBoard(board, rules, position) {
  board.className = "board";
  board.setAttribute("aria-label", "棋盤");
  board.style.gridTemplateColumns = `repeat(${rules.width}, minmax(0, 1fr))`;
  const cells = [];
  for (let y = 1; y <= rules.height; y++) {
    for (let x = 1; x <= rules.width; x++) {
      const at = (cell) => cell.x === x && cell.y === y;
      const cell = document.createElement("div");
      cell.className = "cell" + ((x+y)%2 ? " alt" : "");
      if (rules.walls?.some(at)) cell.classList.add("wall");
      const piece = position.pieces.find((piece) => at(piece.cell));
      const point = position.points?.find((point) => at(point.cell));
      const content = document.createElement("span");
      if (piece) {
        content.className = `piece seat-${piece.seat}`;
        content.textContent = piece.id;
      } else if (point) {
        content.className = "point";
        content.textContent = `+${point.value}`;
      }
      cell.setAttribute("aria-label", `(${x},${y}) ${piece?.id ?? (point ? point.value + " 分" : "空格")}`);
      cell.append(content);
      cells.push(cell);
    }
  }
  board.replaceChildren(...cells);
}

function timeoutNote(position, seat) {
  const timeout = position.timeouts?.find((item) => item.seat === seat);
  return timeout ? `第 ${timeout.turn} 步起超時` : "";
}

(window.renderers ??= {}).board = {
  summary: (rules) => `${rules.width} × ${rules.height} · 雙人`,
  names: (players) => [players[0] || "橙隊", players[1] || "青隊"],
  initial: (rules) => ({
    pieces: rules.pieces, points: rules.points, scores: [0, 0],
    clock_ms: [rules.clock_seconds*1000, rules.clock_seconds*1000], seat: 0,
  }),
  status(match, position, names) {
    if (position.result) {
      return (position.winner ? `${names[position.winner-1]}獲勝` : "平手") +
        (position.result === "timeout" ? " · 對手超時" : "");
    }
    return position.seat ? `第 ${position.turn} 步 · ${names[position.seat-1]}下棋` : "等候第二位棋手";
  },
  scores: (position, remaining, unit = " 分") => position.scores.map((points, index) => ({
    score: points + unit,
    note: timeoutNote(position, index+1) || (remaining !== null && position.seat === index+1 ? remaining : position.clock_ms ? clock(position.clock_ms[index]) : ""),
  })),
  swatches: ["seat-1", "seat-2"],
  draw: drawBoard,
  action: ({piece, to}) => [to?.x, to?.y].every(Number.isInteger) ? `${piece ?? ""} 移到（${to.x}, ${to.y}）` : "",
  step: (index, event, names) => `${names[event.seat-1]} 第 ${index} 步`,
  event: ({move}) => move && !move.piece ? "無路可走，停一手" : move ?
    `${move.piece} 移到（${move.to.x}, ${move.to.y}）${move.points ? `，取得 ${move.points} 分` : ""}` : "",
};

const faults = {
  time: "超時", steps: "超出運算上限", memory: "超出記憶體上限", error: "腳本沒有交出合法動作",
};

const faultOf = (event) => event.fault ?? (event.auto && !event.opening ? "time" : "");

function incidentLabel(event) {
  if (event.opening) return "系統隨機開局";
  const fault = faultOf(event);
  if (!fault) return "";
  if (event.auto) return `${faults[fault]}・章魚代打`;
  return `${fault === "error" ? "腳本出錯" : faults[fault]}・採用最後動作`;
}

function drawScores(node, renderer, position, names, remaining = null) {
  node.replaceChildren(...renderer.scores(position, remaining).map(({score, note}, index) => {
    const row = el("div", {className: "score"});
    if (renderer.swatches) row.append(el("span", {className: `swatch ${renderer.swatches[index]}`}));
    row.append(el("span", {}, names[index]), el("strong", {}, String(score)));
    if (note) row.append(note);
    return row;
  }));
}
