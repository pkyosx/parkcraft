(window.renderers ??= {}).reversi = (() => {
  const square = (cell) => "abcdefgh"[cell.x-1] + cell.y;

  function draw(board, rules, position, players, remaining, event) {
    board.className = "board reversi";
    board.setAttribute("aria-label", "黑白棋棋盤");
    board.style.gridTemplateColumns = "1.2rem repeat(8, minmax(0, 1fr))";
    const label = (text) => {
      const node = document.createElement("span");
      node.className = "axis";
      node.textContent = text;
      node.setAttribute("aria-hidden", "true");
      return node;
    };
    const nodes = [label(""), ...[..."abcdefgh"].map(label)];
    position.board.forEach((row, y) => {
      nodes.push(label(y+1));
      [...row].forEach((side, x) => {
        const at = (cell) => cell.x === x+1 && cell.y === y+1;
        const placed = event?.move?.piece && at(event.move.to);
        const flipped = event?.flipped?.some(at);
        const cell = document.createElement("div");
        cell.className = "cell";
        const name = {B: "黑棋", W: "白棋"}[side] ?? "空格";
        cell.setAttribute("role", "img");
        cell.setAttribute("aria-label", `${square({x: x+1, y: y+1})} ${name}${placed ? "，剛落子" : flipped ? "，剛翻面" : ""}`);
        if (side !== ".") {
          const disc = document.createElement("span");
          disc.className = `disc ${side === "B" ? "disc-black" : "disc-white"}`;
          if (placed) disc.classList.add("placed");
          if (flipped) disc.classList.add("flipped");
          cell.append(disc);
        }
        nodes.push(cell);
      });
    });
    board.replaceChildren(...nodes);
  }

  function describe(event) {
    if (!event.move) return "開局";
    const side = ["黑棋", "白棋"][event.seat-1];
    if (!event.move.piece) return `${side}無處可下，停一手`;
    return `${side}下在 ${square(event.move.to)}，翻轉 ${event.flipped.length} 顆：${event.flipped.map(square).join("、")}`;
  }

  return {
    summary: () => "8 × 8 · 雙人",
    names: (players) => [players[0] || "黑棋", players[1] || "白棋"],
    initial: (rules) => ({
      board: ["........", "........", "........", "...WB...", "...BW...", "........", "........", "........"],
      scores: [2, 2], clock_ms: [rules.clock_seconds*1000, rules.clock_seconds*1000], seat: 0,
    }),
    status: (...args) => renderers.board.status(...args),
    scores: (position, remaining) => renderers.board.scores(position, remaining, " 顆"),
    swatches: ["disc-black", "disc-white"],
    draw,
    action({type, x, y, to}) {
      const cell = to ?? {x, y};
      if (type === "pass") return "停一手";
      if (!Number.isInteger(cell.x) || !Number.isInteger(cell.y)) return "";
      const onBoard = Math.min(cell.x, cell.y) >= 1 && Math.max(cell.x, cell.y) <= 8;
      return `下在 ${onBoard ? square(cell) : `（${cell.x}, ${cell.y}）`}`;
    },
    step: (...args) => renderers.board.step(...args),
    event: describe,
  };
})();
