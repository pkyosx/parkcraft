(window.renderers ??= {}).hearts = (() => {
  const glyphs = {C: "♣", D: "♦", S: "♠", H: "♥"};
  const suitNames = {C: "梅花", D: "方塊", S: "黑桃", H: "紅心"};
  const rank = (card) => card.slice(0, -1);
  const suit = (card) => card.at(-1);
  const label = (card) => glyphs[suit(card)] + rank(card);

  function element(className, text = "") {
    const node = document.createElement("div");
    node.className = className;
    node.textContent = text;
    return node;
  }

  function face(play, winner) {
    const card = element(`card from-${play.seat}`);
    if ("DH".includes(suit(play.card))) card.classList.add("red");
    if (play.seat === winner) card.classList.add("won");
    card.setAttribute("role", "img");
    card.setAttribute("aria-label", suitNames[suit(play.card)] + rank(play.card));
    card.append(element("rank", rank(play.card)), element("suit", glyphs[suit(play.card)]));
    return card;
  }

  function progress(position, index, players, remaining) {
    if (position.phase === "waiting") return players[index] ? "" : "空位";
    const late = position.timeouts?.filter(({seat}) => seat === index + 1) ?? [];
    const playing = late.find(({turn}) => turn > 0);
    if (position.phase === "passing") return late.length ? "章魚代傳" : position.passed[index] ? "已傳牌" : "選牌中";
    if (!position.clock_ms) return "";
    const left = position.seat === index + 1 && remaining !== null ? remaining : clock(position.clock_ms[index]);
    const passed = late.length > (playing ? 1 : 0) ? "章魚代傳 · " : "";
    return passed + (playing ? `第 ${Math.ceil(playing.turn / 4)} 墩起超時` : `剩 ${left}`);
  }

  return {
    summary: () => "52 張 · 四人",
    names: (players) => players.map((name, index) => name || `第 ${index + 1} 席`),
    initial: () => ({
      phase: "waiting", turn: 0, seat: 0, passed: [], card_counts: [0, 0, 0, 0], points_taken: [0, 0, 0, 0],
    }),
    status(match, position, names, remaining) {
      if (position.phase === "waiting") return `候場中，還差 ${match.players.filter((name) => !name).length} 位`;
      if (position.phase === "passing") return `傳三張牌給左家${remaining === null ? "" : ` · 剩 ${remaining}`}`;
      if (position.phase === "playing") {
        const number = Math.ceil(position.turn / 4);
        return `第 ${number} 墩 · ${names[position.seat - 1]} 出牌${position.hearts_broken ? " · 紅心可首引" : ""}`;
      }
      const winners = position.winners.map((seat) => names[seat - 1]).join("、");
      const moon = position.points_taken.indexOf(26);
      return `${winners} 獲勝${moon >= 0 ? " · 全收分牌" : ""}`;
    },
    scores: (position) => position.scores?.map((score) => ({score: `${score} 分`})) ?? [],
    draw(board, rules, position, players, remaining) {
      board.className = "felt";
      board.setAttribute("aria-label", "傷心小棧牌桌");
      const seats = position.card_counts.map((count, index) => {
        const seat = element(`place place-${index + 1}`);
        if (position.seat === index + 1) seat.classList.add("active");
        const details = element("details");
        const pile = element("pile", String(count));
        pile.setAttribute("aria-label", `手牌 ${count} 張`);
        if (position.phase !== "waiting") details.append(pile, element("taken", `${(position.scores ?? position.points_taken)[index]} 分`));
        seat.append(element("name", players[index] || `第 ${index + 1} 席`), details,
          element("state", progress(position, index, players, remaining)));
        return seat;
      });
      const trick = element("trick");
      for (const play of position.trick?.plays ?? []) trick.append(face(play, position.trick.winner));
      board.replaceChildren(...seats, trick);
    },
    action({card, cards}) {
      const show = (name) => /^(10|[2-9JQKA])[CDSH]$/.test(name) ? label(name) : name;
      if (Array.isArray(cards) && cards.length && cards.every((name) => typeof name === "string")) return `傳 ${cards.map(show).join("、")}`;
      return typeof card === "string" ? `打出 ${show(card)}` : "";
    },
    step: (index, event, names) => `${names[event.seat - 1]} ${event.action === "pass" ? "傳牌" : `第 ${event.position.trick.number} 墩`}`,
    event(event, names) {
      const actor = names[event.seat - 1];
      if (event.action === "deal") return "發牌完成，每人 13 張";
      if (event.action === "pass") return `${actor} 傳出三張牌`;
      const {trick} = event.position;
      const result = trick.winner ? `。第 ${trick.number} 墩由 ${names[trick.winner - 1]} 收下，${trick.points} 分` : "";
      return `${actor} 打出 ${label(event.card)}${result}`;
    },
  };
})();
