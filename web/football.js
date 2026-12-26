(window.renderers ??= {}).football = (() => {
  const COLORS = ["#ff7d61", "#5b8def"];
  const canvas = document.createElement("canvas");
  const toggle = document.createElement("button");
  let pitch, playing, frame = 0;

  function stop() {
    cancelAnimationFrame(frame);
    frame = 0;
    toggle.textContent = "▶ 從這裡播放";
  }

  // Whoever picks another moment wants to see that one.
  for (const kind of ["pointerdown", "keydown"]) {
    document.addEventListener(kind, ({target}) => { if (frame && target.closest?.(".replay, .jumps")) stop(); }, true);
  }

  const lasting = (event) => 500 + FootballPitch.extra(event);

  function paint(events, step, since, players, still) {
    const width = canvas.clientWidth, small = width < 640;
    canvas.style.aspectRatio = small ? "5 / 4" : "16 / 9";
    pitch.resize(width, canvas.clientHeight);
    const ended = Boolean(events[step].position.result) && since >= 500;
    pitch.draw({events, step, since, now: performance.now(), still, small, ended, players: players.map((name, at) => ({name, color: COLORS[at]}))});
  }

  function play(events, from, players) {
    let step = from, began = performance.now();
    const loop = () => {
      let since = performance.now() - began;
      while (step < events.length - 1 && since >= lasting(events[step])) {
        since -= lasting(events[step]);
        began += lasting(events[step++]);
      }
      paint(events, step, since, players, false);
      if (step === events.length - 1 && since > 1500) {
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

  return {
    summary: (rules) => `${rules.players} 對 ${rules.players} · 上下半場`,
    names: (players) => players.map((name, at) => name || ["橘隊", "藍隊"][at]),
    initial: () => ({turn: 0, half: 1, left: 900, scores: [0, 0]}),
    status: (match, position, names) => position.result ? position.winners ? `${names[position.winners[0] - 1]} 獲勝` : "平手" :
      `${position.half === 1 ? "上" : "下"}半場 · 剩 ${clock(position.left * 100)}`,
    // The picture has its own scoreboard.
    scores: () => [],
    draw(board, rules, position, players, remaining, event) {
      if (frame && playing === match.id) return;
      stop();
      board.className = "pitch";
      board.setAttribute("aria-label", "足球場");
      if (!event) return board.replaceChildren();
      toggle.type = "button";
      if (canvas.parentNode !== board) board.replaceChildren(canvas, toggle);
      pitch ??= new FootballPitch(canvas);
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
      paint(events, step, event.frames.length * 100, players, true);
    },
    action: ({orders}) => Array.isArray(orders) ? orders.map((order, at) => `${at + 1} 號 ${[].concat(order).join(" ")}`).join("、") : "",
    step: (index, event) => `${clock(index * 500)}`,
    event: (event) => event.text ?? "",
  };
})();
