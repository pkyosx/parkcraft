(window.renderers ??= {}).armies = (() => {
  const canvas = document.createElement("canvas");
  const toggle = document.createElement("button");
  let field, playing, chosen = 0, frame = 0, shown;

  function stop() {
    cancelAnimationFrame(frame);
    frame = 0;
    toggle.textContent = "▶ 從這裡播放";
  }

  // Whoever picks another moment wants to see that one.
  for (const kind of ["pointerdown", "keydown"]) {
    document.addEventListener(kind, ({target}) => { if (frame && target.closest?.(".replay, .jumps")) stop(); }, true);
  }

  // A replay from a run has no times of its own.
  const lasting = (event) => event.round ? 5000 + (event.round.popped.length >= 4 ? 1500 : 0) : 1600;

  function paint(events, step, since, players, still) {
    const width = canvas.parentNode?.clientWidth ?? 0, small = width < 640, height = ArmiesField.heightFor(width, small);
    canvas.style.height = `${height}px`;
    field.resize(width, height);
    shown = {events, step, since, still, players};
    const ended = Boolean(events[step].position.result) && (still || since > 4100);
    field.draw({events, step, since, now: performance.now(), still, small, ended, chosen, players: players.map((name) => ({name}))});
  }

  canvas.addEventListener("click", (event) => {
    const seat = field.seatAt(event.offsetX, event.offsetY);
    chosen = seat === chosen ? 0 : seat;
    if (!frame) paint(shown.events, shown.step, shown.since, shown.players, true);
  });

  function play(events, from, players) {
    let step = from, began = performance.now();
    const loop = () => {
      let since = performance.now() - began;
      while (step < events.length - 1 && since >= lasting(events[step])) {
        since -= lasting(events[step]);
        began += lasting(events[step++]);
      }
      paint(events, step, since, players, false);
      // The words around the field may not tell a round before it is on the screen.
      const told = events[step].round && since < ArmiesField.DONE ? step - 1 : step;
      if (told !== cursor) {
        cursor = told;
        display();
      }
      if (step === events.length - 1 && since > 8000) {
        stop();
        cursor = null;
        display();
        return;
      }
      frame = requestAnimationFrame(loop);
    };
    toggle.textContent = "❚❚ 暫停";
    frame = requestAnimationFrame(loop);
    return () => step;
  }

  const team = (number) => ArmiesField.TEAMS[number].name;

  return {
    summary: (rules) => `兩隊各 ${rules.team_size} 人 · 100 個角色`,
    names: (players) => (players.length === 10 ? players : Array(10).fill("")).map((name, index) => name || `第 ${index + 1} 席`),
    initial: () => ({phase: "waiting", turn: 0, seat: 0, round: 0, points: [0, 0]}),
    status(match, position, names) {
      if (position.phase === "waiting") return `候場中，還差 ${match.players.filter((name) => !name).length} 位`;
      if (position.phase === "picking") return `搶角色 · ${names[position.seat - 1]} 選`;
      const score = `${team(1)} ${position.points[0]} 分，${team(2)} ${position.points[1]} 分`;
      if (position.phase === "playing") return position.round > 1 ? `第 ${position.round - 1} 回合結束 · ${score}` : "選好角色，準備出發";
      return `${position.winning_team ? `${team(position.winning_team)}獲勝` : "平手"} · ${score}`;
    },
    scores: () => [],
    draw(board, rules, position, players, remaining, event) {
      if (frame && playing === match.id) return;
      stop();
      board.className = "armies";
      board.setAttribute("aria-label", "兩軍大戰的戰場");
      if (!event) return board.replaceChildren();
      toggle.type = "button";
      if (canvas.parentNode !== board) board.replaceChildren(canvas, toggle);
      field ??= new ArmiesField(canvas);
      const events = match.events, step = events.indexOf(event);
      let at;
      toggle.onclick = () => {
        if (frame) {
          cursor = at();
          stop();
          return display();
        }
        playing = match.id;
        at = play(events, step === events.length - 1 ? 0 : step, players);
      };
      paint(events, step, 1e6, players, true);
    },
    action({kind, orders}) {
      if (typeof kind === "string") return `選 ${kind}`;
      return Array.isArray(orders) ? orders.map((order) => `${order?.unit} 號到 (${order?.x}, ${order?.y})`).join("、") : "";
    },
    step: (index, event, names) => event.round ? `第 ${event.round.number} 回合` : event.seat ? `${names[event.seat - 1]} 選角色` : "開場",
    event: (event, names) => ArmiesField.describe(event, names),
  };
})();
