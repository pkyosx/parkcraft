(window.renderers ??= {}).ninetynine = (() => {
  const {element, face, known, label} = cards;
  const LIMIT = 99;
  const TENSE = 80;
  const rank = (card) => card.slice(0, -1);
  const outOf = (position, seat) => position.outs?.findIndex((out) => out.seat === seat) ?? -1;
  const placeOf = (position, seat) => {
    const at = outOf(position, seat);
    return at >= 0 ? 4 - at : position.winners?.includes(seat) ? 1 : 0;
  };
  const signed = (change) => change > 0 ? `+${change}` : `−${-change}`;

  function effect({card, change, target}, names) {
    if (card === "AS") return "點數歸零";
    switch (rank(card)) {
      case "4": return "迴轉";
      case "5": return `指定 ${names[target - 1]}`;
      case "J": return "點數不變";
      case "K": return "直接到 99";
      case "10": case "Q": return signed(change);
      case "A": return "+1";
    }
    return `+${rank(card)}`;
  }

  function progress(position, seat, players, remaining) {
    if (position.phase === "waiting") return players[seat - 1] ? "" : "空位";
    const place = placeOf(position, seat);
    if (place) return `第 ${place} 名${place === 1 ? "" : " · 出局"}`;
    const late = position.timeouts?.find((timeout) => timeout.seat === seat);
    if (late) return `第 ${late.turn} 手起超時`;
    if (!position.clock_ms) return position.seat === seat ? "輪到這位" : "";
    return `剩 ${position.seat === seat && remaining !== null ? remaining : clock(position.clock_ms[seat - 1])}`;
  }

  function meter(position) {
    const {total = 0, direction, draw_left: left, power_left: power} = position;
    const box = element("count99");
    box.classList.toggle("tense", total >= TENSE);
    box.classList.toggle("edge", total >= 90);
    box.style.setProperty("--full", total / LIMIT);
    box.setAttribute("role", "img");
    box.setAttribute("aria-label", `目前 ${total} 點`);
    box.append(element("total", String(total)));
    const way = element("way", direction < 0 ? "↺ 逆時針" : "↻ 順時針");
    return [box, way, element("left", position.phase === "waiting" ? "" : `牌堆 ${left} · 功能牌剩 ${power}`)];
  }

  return {
    summary: () => "52 張 · 四人",
    names: (players) => players.map((name, index) => name || `第 ${index + 1} 席`),
    initial: () => ({phase: "waiting", turn: 0, seat: 0, total: 0, direction: 1, card_counts: [0, 0, 0, 0], outs: []}),
    status(match, position, names, remaining) {
      if (position.phase === "waiting") return `候場中，還差 ${match.players.filter((name) => !name).length} 位`;
      if (position.result) return `${names[position.winners[0] - 1]} 獲勝`;
      return `桌上 ${position.total} 點 · 輪到 ${names[position.seat - 1]}${remaining === null ? "" : ` · 剩 ${remaining}`}`;
    },
    scores: (position) => position.scores?.map((score, index) => ({score: `第 ${placeOf(position, index + 1)} 名`, note: `撐過 ${score} 人`})) ?? [],
    draw(board, rules, position, players, remaining, event) {
      board.className = "felt ninetynine";
      board.setAttribute("aria-label", "九九牌桌");
      const seats = position.card_counts.map((count, index) => {
        const seat = element(`place place-${index + 1}`);
        if (position.seat === index + 1) seat.classList.add("active");
        const at = outOf(position, index + 1);
        if (at >= 0) seat.classList.add("out");
        const details = element("details");
        if (at >= 0) {
          // The last hand stays open, so that everybody can check it.
          details.classList.add("open");
          details.append(...position.outs[at].cards.map((card) => face(card, "tiny")));
        } else if (position.phase !== "waiting") {
          const pile = element("pile", String(count));
          pile.setAttribute("aria-label", `手牌 ${count} 張`);
          details.append(pile);
        }
        seat.append(element("name", players[index] || `第 ${index + 1} 席`), details, element("state", progress(position, index + 1, players, remaining)));
        return seat;
      });
      const middle = element("middle");
      const card = element("played");
      if (event?.action === "play") card.append(face(event.card), element("effect", effect(event, players)));
      if (event?.action === "out") card.append(element("effect", "出局！"));
      middle.append(card, ...meter(position));
      board.replaceChildren(...seats, middle);
    },
    action({card, change, target}) {
      if (typeof card !== "string") return "";
      const extra = [Number.isInteger(change) ? signed(change) : "", Number.isInteger(target) ? `指定第 ${target} 席` : ""].filter(Boolean).join("，");
      return `打出 ${known(card) ? label(card) : card}${extra ? `（${extra}）` : ""}`;
    },
    step(index, event, names) {
      const actor = names[event.seat - 1];
      return event.action === "out" ? `${actor} 出局` : `${actor} 第 ${event.position.turn - (event.position.result ? 0 : 1)} 手`;
    },
    event(event, names) {
      const actor = names[event.seat - 1];
      const {position} = event;
      if (event.action === "deal") return `發牌完成，每人 5 張，${names[position.seat - 1]} 先出`;
      if (event.action === "out") {
        const out = position.outs.at(-1);
        const after = position.result ? `${names[position.winners[0] - 1]} 獲勝` : `點數回到 ${position.total}`;
        return `${actor} 出局：${out.cards.map(label).join("、")} 都會超過 99。${after}`;
      }
      return `${actor} 打出 ${label(event.card)}，${effect(event, names)}，桌上 ${position.total} 點`;
    },
  };
})();
