// Draws a football match on a canvas. The page tells which event is on and for how
// long; everything shown comes from events that are already on air.
(() => {
  const TICK = 100;
  const DEPTH = 0.62;
  const HL = 2800, HW = 1800, GOAL = 330, NET = 170, FENCE = 70;
  const TALL = 1.32;
  // How much of the pitch is seen. The wide view has room for the crowd that laughs.
  const WIDE = 5000, NEAR = 2700, CLOSE = 3300;
  // Up to here the first row of the stand is seen.
  const ROW = -1450;
  const BALL = 50;
  // From the ground to the top of the antenna.
  const HEAD = 375;
  const CHEER = 3000, SLOW = 5400, LAUGH = 3900;
  // What the server adds to a step, in milliseconds.
  const GOAL_REST = 9000, BREAK = 4500, HOLD = 1800;
  const INK = "#231b1e", CREAM = "#fff4dc", GOLD = "#ffc862", SHELL = "#fffaf0", SCREEN = "#2a2440", EYE = "#9ff3e6";
  const FONT = '"Noto Sans TC","PingFang TC","Microsoft JhengHei",sans-serif';
  const GOALS = new Set(["goal", "own_goal", "empty_goal"]);
  const UP = 0, SLIDE = 1, TUMBLE = 2, WHIFF = 3, DIVE = 4;
  const SHOUTS = {whiff: "踢空！", bump: "砰！", save: "救到了！", post: "打到門柱！", tackle: "鏟到了！", tackle_miss: "鏟空…"};

  const clamp = (n, low, high) => Math.min(high, Math.max(low, n));
  const lerp = (a, b, p) => a + (b - a) * p;
  const ease = (p) => 1 - (1 - clamp(p, 0, 1)) ** 3;
  const goalOf = (event) => event?.incidents?.find(({type}) => GOALS.has(type));
  const kickedOff = (event) => event.incidents?.some(({type}) => type === "kickoff");

  /** How long the last picture of a step stays on. */
  function extra(event) {
    const has = (type) => event.incidents?.some((incident) => incident.type === type);
    if (goalOf(event)) return event.position.result ? CHEER : GOAL_REST;
    if (event.position.result) return 0;
    return has("half_time") ? BREAK : has("whiff") ? HOLD : 0;
  }
  const lasting = (event) => event.frames.length * TICK + extra(event);

  /** Where the slow motion begins, just before the shot, and how fast it has to run. */
  function replayOf(events, step) {
    const goal = goalOf(events[step]);
    let where = step, back = 0;
    const end = events[step].frames.length * TICK;
    for (let at = step; at >= Math.max(0, step - 9); at--) {
      const shot = events[at].incidents?.findLast(({type, player, tick}) => (type === "shot" || type === "pass") && player === goal.player && (at < step || tick <= goal.tick));
      if (at < step) back += events[at].frames.length * TICK;
      where = at;
      if (shot) { back -= shot.tick * TICK; break; }
      if (kickedOff(events[at])) break;
      if (at === step - 9) back = 1500;
    }
    // A little of the run-up belongs to it.
    const length = clamp(back + 900, 1400, 4600) + end;
    return {length, speed: clamp(length / (SLOW - 500), 0.3, 1)};
  }
  const chance = (n) => { const x = Math.sin(n * 127.1 + 311.7) * 43758.5453; return x - Math.floor(x); };

  function box(c, x, y, w, h, r, fill) {
    c.beginPath();
    c.roundRect(x, y, w, h, r);
    c.fillStyle = fill;
    c.fill();
  }
  function disc(c, x, y, rx, ry, fill) {
    c.beginPath();
    c.ellipse(x, y, rx, ry, 0, 0, 7);
    c.fillStyle = fill;
    c.fill();
  }
  function stroke(c, color, width, path) {
    c.beginPath();
    path(c);
    c.strokeStyle = color;
    c.lineWidth = width;
    c.lineCap = c.lineJoin = "round";
    c.stroke();
  }
  function text(c, words, x, y, size, fill, edge = "", align = "center") {
    c.font = `700 ${size}px ${FONT}`;
    c.textAlign = align;
    c.textBaseline = "middle";
    if (edge) {
      c.lineJoin = "round";
      c.lineWidth = size / 4;
      c.strokeStyle = edge;
      c.strokeText(words, x, y);
    }
    c.fillStyle = fill;
    c.fillText(words, x, y);
  }

  function eyes(c, mood, look, t) {
    const blink = t % 2800 < 130 ? 0.15 : 1;
    for (const x of [-27, 27]) {
      if (mood === "happy") stroke(c, EYE, 8, () => { c.moveTo(x - 13, 4); c.quadraticCurveTo(x, -18, x + 13, 4); });
      else if (mood === "sad") stroke(c, EYE, 8, () => { c.moveTo(x - 12, -6); c.quadraticCurveTo(x, 12, x + 12, -6); });
      else if (mood === "dizzy") stroke(c, GOLD, 7, () => { c.moveTo(x - 10, -10); c.lineTo(x + 10, 10); c.moveTo(x + 10, -10); c.lineTo(x - 10, 10); });
      else if (mood === "wow") stroke(c, EYE, 7, () => c.arc(x, 0, 14, 0, 7));
      else disc(c, x + look * 7, 0, 9, 13 * blink, EYE);
    }
  }

  // The same clockwork robot as at the other tables, with legs that can run.
  function robot(c, p) {
    const {color, number, mood, look, run, pace, t, keeper, arms, face} = p;
    const step = Math.sin(run) * pace, bounce = Math.abs(Math.cos(run)) * 9 * pace;
    c.save();
    c.translate(-58, -78 - bounce);
    c.rotate(t / 160 + run);
    for (const y of [-15, 15]) stroke(c, GOLD, 8, () => c.arc(0, y, 13, 0, 7));
    c.restore();
    for (const s of [-1, 1]) {
      const lift = Math.max(0, s * Math.cos(run)) * 24 * pace;
      box(c, s * 22 - 13 + s * step * 24, -26 - lift, 28, 28, 11, "#3b335c");
    }
    const arm = (x, angle, light) => {
      c.save();
      c.translate(x, -92 - bounce);
      c.rotate(angle);
      box(c, -11, -4, 22, 54, 11, color);
      if (light) box(c, -11, -4, 22, 54, 11, "rgba(255,255,255,.14)");
      disc(c, 0, 50, keeper ? 18 : 13, keeper ? 18 : 13, keeper ? GOLD : CREAM);
      c.restore();
    };
    const swing = step * 0.9;
    arm(-38, arms ? 2.5 + Math.sin(t / 90) * 0.25 : 0.25 + swing);
    box(c, -46, -112 - bounce, 92, 96, 30, color);
    box(c, -46, -50 - bounce, 92, 34, 17, "rgba(0,0,0,.12)");
    c.save();
    c.scale(face, 1);
    text(c, number, 0, -68 - bounce, 46, "#fff", "rgba(35,27,30,.55)");
    c.restore();
    arm(38, arms ? -2.5 - Math.sin(t / 90) * 0.25 : -0.25 + swing, true);
    c.save();
    c.translate(0, -172 - bounce * 1.2);
    c.rotate(Math.sin(t / 500 + number) * 0.03 - step * 0.05);
    stroke(c, "#d8d2ea", 7, () => { c.moveTo(0, -60); c.lineTo(0, -84); });
    disc(c, 0, -90, 12, 12, color);
    box(c, -72, -62, 144, 122, 50, SHELL);
    box(c, -56, -36, 112, 68, 32, SCREEN);
    box(c, -46, -30, 40, 10, 5, "rgba(255,255,255,.14)");
    if (keeper) box(c, -74, -46, 148, 15, 7, GOLD);
    eyes(c, mood, look, t + number * 370);
    c.restore();
  }

  function octopus(c, x, y, size, color, hop, fall = 0) {
    c.save();
    c.translate(x, y - hop);
    if (fall) {
      c.translate(0, -size * 0.3);
      c.rotate(fall);
      c.translate(0, size * 0.3);
    }
    c.scale(size / 64, size / 64);
    c.translate(-32, -59.5);
    stroke(c, "#b9a7e8", 4.6, () => c.arc(32, 32, 24.6, Math.PI, 0));
    box(c, 19, 43, 26, 12, 0, color);
    for (const [a, b] of [[19.3, 51], [27.8, 54.6], [36.2, 54.6], [44.7, 51]]) disc(c, a, b, 4.9, 4.9, color);
    disc(c, 32, 30, 20, 20, color);
    for (const e of [23.8, 40.2]) {
      if (fall) stroke(c, INK, 1.8, () => { c.moveTo(e - 3, 35); c.quadraticCurveTo(e, 30, e + 3, 35); });
      else disc(c, e, 34, 2.4, 3, INK);
    }
    if (fall) disc(c, 32, 40, 3.6, 3, INK);
    for (const q of [2.4, 52]) box(c, q, 24.5, 9.6, 17, 4.6, "#b9a7e8");
    c.restore();
  }

  function palm(c, x, y, s) {
    c.save();
    c.translate(x, y);
    c.scale(s, s);
    disc(c, 10, 0, 120, 26, "rgba(0,0,0,.14)");
    stroke(c, "#a8714b", 34, () => { c.moveTo(0, 0); c.quadraticCurveTo(-30, -170, 24, -330); });
    for (let i = 0; i < 7; i++) {
      const a = Math.PI * (1.02 + i * 0.16);
      stroke(c, i % 2 ? "#3fae8c" : "#45a588", 38, () => {
        c.moveTo(24, -330);
        c.quadraticCurveTo(24 + Math.cos(a) * 120, -350 + Math.sin(a) * 110, 24 + Math.cos(a) * 215, -300 + Math.sin(a) * 60);
      });
    }
    for (const q of [-4, 36]) disc(c, q, -318, 20, 20, "#8a5a3c");
    c.restore();
  }

  const WORLD = {left: -3700, right: 3700, top: -2350, bottom: 1560};

  // Everything that does not move is drawn once.
  function scenery(scale) {
    const canvas = document.createElement("canvas");
    canvas.width = (WORLD.right - WORLD.left) * scale;
    canvas.height = (WORLD.bottom - WORLD.top) * scale;
    const c = canvas.getContext("2d");
    c.scale(scale, scale);
    c.translate(-WORLD.left, -WORLD.top);
    const sky = c.createLinearGradient(0, WORLD.top, 0, -1750);
    [["0", "#5f9fe0"], [".7", "#a5d3f0"], ["1", "#fff0d2"]].forEach(([at, color]) => sky.addColorStop(Number(at), color));
    c.fillStyle = sky;
    c.fillRect(WORLD.left, WORLD.top, 7400, 700);
    for (const [x, y, s] of [[-2700, -2180, 1], [-900, -2240, 0.7], [1300, -2200, 1.1], [2900, -2130, 0.8]]) {
      for (const [dx, dy, r] of [[0, 0, 80], [90, 20, 60], [-90, 24, 56], [30, -40, 60]]) disc(c, x + dx * s, y + dy * s, r * s * 1.3, r * s * 0.8, "#fff8ea");
    }
    c.fillStyle = "#3fa9b3";
    c.fillRect(WORLD.left, -1900, 7400, 420);
    for (let i = 0; i < 60; i++) box(c, WORLD.left + chance(i) * 7300, -1880 + chance(i + 99) * 160, 60 + chance(i + 7) * 110, 7, 4, "rgba(232,251,244,.55)");
    c.fillStyle = "#ffe0a6";
    c.beginPath();
    c.moveTo(WORLD.left, -1640);
    for (let x = WORLD.left; x <= WORLD.right; x += 200) c.lineTo(x, -1650 + Math.sin(x / 330) * 26);
    c.lineTo(WORLD.right, WORLD.bottom);
    c.lineTo(WORLD.left, WORLD.bottom);
    c.fill();
    for (let i = 0; i < 260; i++) disc(c, WORLD.left + chance(i) * 7400, -1560 + chance(i + 500) * 3100, 9, 5, i % 3 ? "#e8c284" : "#fff8ea");
    for (const [x, y, s] of [[-3380, -1420, 1.1], [3370, -1400, 1.2], [-3500, 560, 1.25], [3500, 700, 1.2]]) palm(c, x, y, s);
    // Stand
    for (let row = 0; row < 3; row++) {
      box(c, -2500, -1600 + row * 105, 5000, 110, 10, ["#a8714b", "#c18457", "#d2986a"][row]);
      box(c, -2500, -1600 + row * 105, 5000, 14, 5, "rgba(255,255,255,.18)");
    }
    const top = -HW * DEPTH, height = 2 * HW * DEPTH;
    box(c, -HL - 330, top - 90, 2 * HL + 660, height + 190, 90, "#62bf96");
    for (let i = 0; i < 14; i++) {
      c.fillStyle = i % 2 ? "#6cc9a0" : "#77d1aa";
      c.fillRect(-HL + i * 400, top, 400, height);
    }
    c.save();
    c.scale(1, DEPTH);
    const line = (path) => stroke(c, "rgba(255,248,234,.92)", 12, path);
    line(() => c.rect(-HL, -HW, 2 * HL, 2 * HW));
    line(() => { c.moveTo(0, -HW); c.lineTo(0, HW); });
    line(() => c.arc(0, 0, 420, 0, 7));
    for (const s of [-1, 1]) line(() => c.rect(s < 0 ? -HL : HL - 650, -800, 650, 1600));
    disc(c, 0, 0, 16, 16, "#fff8ea");
    c.restore();
    return canvas;
  }

  function fence(c, y, from, to) {
    box(c, from, y - 50, to - from, 16, 6, "#d2986a");
    box(c, from, y - 24, to - from, 14, 6, "#c18457");
    for (let x = from; x <= to; x += 200) box(c, x - 9, y - 62, 18, 66, 6, "#a8714b");
  }

  function net(c, s, front) {
    const x = s * HL, back = s * (HL + NET), near = GOAL * DEPTH, high = 250;
    if (!front) {
      c.beginPath();
      c.moveTo(x, -near - high); c.lineTo(back, -near - high * 0.8); c.lineTo(back, near - high * 0.8); c.lineTo(back, near); c.lineTo(x, near); c.lineTo(x, -near);
      c.fillStyle = "rgba(255,255,255,.2)";
      c.fill();
      for (let i = 0; i <= 8; i++) {
        const y = lerp(-near, near, i / 8);
        stroke(c, "rgba(255,255,255,.55)", 4, () => { c.moveTo(x, y - high); c.lineTo(back, y - high * 0.8); c.lineTo(back, y); });
      }
      for (let i = 0; i < 5; i++) stroke(c, "rgba(255,255,255,.45)", 4, () => { c.moveTo(back, -near - high * 0.2 * i); c.lineTo(back, near - high * 0.2 * i); });
      stroke(c, "#fff8ea", 20, () => { c.moveTo(x, -near); c.lineTo(x, -near - high); });
      return;
    }
    stroke(c, "#fff8ea", 20, () => { c.moveTo(x, -near - high); c.lineTo(x, near - high); c.lineTo(x, near); });
  }

  function star(c, x, y, r, fill) {
    c.beginPath();
    for (let i = 0; i < 10; i++) {
      const a = i * Math.PI / 5 - Math.PI / 2, q = i % 2 ? r * 0.45 : r;
      c.lineTo(x + Math.cos(a) * q, y + Math.sin(a) * q);
    }
    c.closePath();
    c.fillStyle = fill;
    c.fill();
  }

  class Pitch {
    constructor(canvas) {
      this.canvas = canvas;
      this.c = canvas.getContext("2d", {alpha: false});
      this.runs = Array(10).fill(0);
      this.faces = Array.from({length: 10}, (_, p) => p < 5 ? 1 : -1);
      this.poses = Array.from({length: 10}, () => ({pose: UP, since: 0}));
      this.camera = null;
      this.apart = Array.from({length: 10}, () => ({x: 0, y: 0}));
      this.trail = [];
      this.last = 0;
    }

    /** The picture at a moment: positions between two ticks. Tick 0 is the end of the event before. */
    static between(events, step, ms) {
      const event = events[step];
      const list = event.frames;
      const before = kickedOff(event) || !step ? list[0] : events[step - 1].frames.at(-1);
      const at = clamp(ms / TICK, 0, list.length);
      const n = Math.min(Math.floor(at), list.length - 1), part = at - n;
      const from = n ? list[n - 1] : before, to = list[n];
      return {from, to, part, mix: (i) => lerp(from[i], to[i], part)};
    }

    static extra(event) { return extra(event); }

    /** What is on: play, a look at whoever kicked the air, cheers, the slow motion, or the wait for the kick-off. */
    static phase(event, since) {
      const goal = goalOf(event);
      const played = event.frames.length * TICK;
      if (!goal && since >= played && extra(event) === HOLD) return {name: "blunder", goal: null, ms: since - played};
      if (!goal || since < played) return {name: "play", goal: null, ms: since};
      const after = since - played;
      if (after < CHEER || event.position.result) return {name: "cheer", goal, ms: after};
      if (after < CHEER + SLOW) return {name: "slow", goal, ms: after - CHEER};
      return {name: "back", goal, ms: after - CHEER - SLOW};
    }

    resize(width, height) {
      const ratio = Math.min(globalThis.devicePixelRatio || 1, 2);
      const w = Math.round(width * ratio), h = Math.round(height * ratio);
      if (this.canvas.width !== w || this.canvas.height !== h) [this.canvas.width, this.canvas.height] = [w, h];
    }

    /** scene: events, step, since (ms in this event), now (ms), players [{name, color}], ended, still, small, bare */
    draw(scene) {
      const {events, step, players, still} = scene;
      const event = events[step];
      if (!event) return;
      const c = this.c, W = this.canvas.width, H = this.canvas.height;
      const now = still ? 0 : scene.now, passed = clamp(now - this.last, 0, 100);
      this.last = now;
      const phase = Pitch.phase(event, still ? Math.min(scene.since, event.frames.length * TICK) : scene.since);
      let where = step, ms = scene.since, slow = false, rate = 1;
      if (phase.name === "slow") {
        slow = true;
        const {length, speed} = replayOf(events, step);
        rate = speed;
        let back = event.frames.length * TICK - length + phase.ms * speed;
        while (back < 0 && where > 0 && !kickedOff(events[where])) back += events[--where].frames.length * TICK;
        ms = Math.max(0, back);
        while (where < step && ms > events[where].frames.length * TICK) ms -= events[where++].frames.length * TICK;
      }
      // The first picture after a kick-off or a jump has nothing to follow on from.
      const cut = this.slow !== slow || this.event !== where && (kickedOff(events[where]) || Math.abs(where - (this.event ?? -9)) > 1);
      this.event = where;
      const {from, to, mix} = Pitch.between(events, where, still ? Infinity : ms);
      const ball = {x: mix(0), y: mix(1), z: mix(2)}, real = {...ball};

      this.spread(mix, real, still || cut ? Infinity : passed);
      const at = (p) => ({x: mix(4 + 3 * p) + this.apart[p].x, y: mix(5 + 3 * p) + this.apart[p].y});
      const winner = event.position.winners?.[0];
      const party = scene.ended ? (winner ? [winner - 1] : [0, 1]) : null;
      const wide = scene.small ? NEAR : WIDE;
      // The camera goes to the scorer, who should not hide behind the others, or to whoever lies there after kicking the air.
      const joke = phase.name === "blunder" ? event.incidents.findLast(({type}) => type === "whiff").player : -1;
      const near = still ? 0 : phase.name === "cheer" ? ease((phase.ms - 500) / 700) : joke >= 0 ? ease(Math.min(phase.ms / 350, (HOLD - phase.ms) / 300)) : 0;
      const hero = near && phase.name === "cheer" && phase.goal.type !== "own_goal" ? phase.goal.player : joke;
      const play = scene.small ? {span: wide, x: ball.x, y: null} : this.framing(at, ball, W / H);
      if (!this.span || still || cut) this.span = play.span;
      this.span = lerp(this.span, play.span, 1 - Math.exp(-passed / 900));
      const seen = hero >= 0 ? at(hero) : ball;
      const covered = scene.bare ? 0 : scene.small ? 84 / 800 : 98 / 1920;
      const span = slow ? wide * 0.5 : lerp(this.span, joke >= 0 ? this.closeUp(at, seen, wide, H / W, covered) : wide * 0.55, hero >= 0 ? near : 0);
      const scale = W / span, tall = H / scale;
      const limit = Math.max(0, WORLD.right - 60 - span / 2);
      const pan = scene.small ? clamp(ball.y * DEPTH * (tall < 2500 ? 0.8 : 0) - 190, WORLD.top + tall / 2, WORLD.bottom - tall / 2) : Math.min(ROW + tall / 2, WORLD.bottom - 330 - tall / 2);
      const close = slow ? 1 : hero >= 0 ? near : 0;
      // Nobody in a close-up should have the scoreboard in front of the face.
      const board = span * covered;
      const middle = joke >= 0 ? seen.y * DEPTH + 150 - tall / 2 : seen.y * DEPTH - 190 - board / 2;
      const aim = {x: clamp(lerp(play.x, seen.x, close), -limit, limit), y: clamp(lerp(pan, middle, close), WORLD.top + tall / 2, WORLD.bottom - tall / 2)};
      if (!this.camera || still || cut) this.camera = {...aim};
      this.slow = slow;
      const follow = 1 - Math.exp(-passed / (close ? 160 : 380));
      this.camera.x = lerp(this.camera.x, aim.x, follow);
      this.camera.y = lerp(this.camera.y, aim.y, follow);

      const quality = Math.min(1, (W / (scene.small ? wide : CLOSE)) * 1.05);
      if (!this.back || Math.abs(this.quality - quality) > quality * 0.08) [this.back, this.quality] = [scenery(quality), quality];
      c.setTransform(1, 0, 0, 1, 0, 0);
      c.fillStyle = "#ffe0a6";
      c.fillRect(0, 0, W, H);
      const shake = phase.name === "cheer" && !still ? Math.max(0, 1 - phase.ms / 400) * 14 : 0;
      c.setTransform(scale, 0, 0, scale, W / 2 - this.camera.x * scale + Math.sin(now / 17) * shake, H / 2 - this.camera.y * scale + Math.cos(now / 13) * shake);
      c.drawImage(this.back, WORLD.left, WORLD.top, WORLD.right - WORLD.left, WORLD.bottom - WORLD.top);
      this.crowd(c, now, phase, players, span, still ? -1 : this.laughter(events, where, slow ? ms : scene.since), Boolean(party));

      const edge = HW * DEPTH + FENCE;
      fence(c, -HW * DEPTH - 14, -HL - 260, HL + 260);
      net(c, -1);
      net(c, 1);

      const scorer = phase.goal && phase.name !== "slow" ? (phase.goal.type === "own_goal" ? 1 - Math.floor(phase.goal.player / 5) : Math.floor(phase.goal.player / 5)) : -1;
      const list = [];
      for (let p = 0; p < 10; p++) {
        const {x, y} = at(p), pose = to[6 + 3 * p];
        const vx = to[4 + 3 * p] - from[4 + 3 * p], vy = to[5 + 3 * p] - from[5 + 3 * p];
        const pace = scene.ended || phase.name === "cheer" || phase.name === "back" || phase.name === "blunder" ? 0 : Math.hypot(vx, vy);
        this.runs[p] += pace * passed * rate / 3400;
        if (Math.abs(vx) > 9) this.faces[p] = Math.sign(vx);
        else if (pace < 9) this.faces[p] = ball.x < x ? -1 : 1;
        const state = this.poses[p];
        if (state.pose !== pose) Object.assign(state, {pose, since: now});
        list.push({y: y + (p === hero ? 260 : 0), paint: () => this.player(c, {p, x, y, vx, vy, pace, pose, age: still ? 400 : (now - state.since) * rate, now, ball, players, scorer, party, hero: phase.goal?.player === p && scorer === Math.floor(p / 5), phase})});
      }
      this.follow(real, still || cut, passed * rate);
      list.push({y: real.y + (to[3] >= 0 ? 6 : 0), paint: () => this.ball(c, real)});
      list.sort((a, b) => a.y - b.y);
      for (const item of list) item.paint();
      net(c, -1, true);
      net(c, 1, true);
      fence(c, edge, -HL - 260, HL + 260);
      if (!still) this.shouts(c, events, where, slow ? ms : scene.since, rate, slow);
      if (party && !still) this.confetti(c, now % 2600, party.map((team) => players[team].color), W, H);
      else if (phase.name === "cheer" && !still) this.confetti(c, phase.ms, [players[scorer].color], W, H);
      c.setTransform(1, 0, 0, 1, 0, 0);
      if (!scene.bare) this.board(c, W, H, scene, phase);
    }

    /** Players who stand on top of each other are drawn a little apart. Whoever is at the ball stays there. */
    spread(mix, ball, passed) {
      const spots = this.apart.map((_, p) => ({x: mix(4 + 3 * p), y: mix(5 + 3 * p)}));
      const held = spots.map(({x, y}) => clamp((Math.hypot(x - ball.x, y - ball.y) - 60) / 200, 0.08, 1));
      const now = spots.map((spot) => ({...spot}));
      for (let round = 0; round < 8; round++) {
        for (let a = 0; a < 10; a++) {
          for (let b = a + 1; b < 10; b++) {
            let dx = (now[b].x - now[a].x) / 200, dy = (now[b].y - now[a].y) * DEPTH / 130;
            let gap = Math.hypot(dx, dy);
            if (gap >= 1) continue;
            if (gap < 0.02) [dx, dy, gap] = [a % 2 ? 0.016 : -0.016, 0.012, 0.02];
            const push = (1 - Math.min(gap, 0.98)) / gap * 0.6, sum = held[a] + held[b];
            now[a].x -= dx * push * 200 * held[a] / sum;
            now[b].x += dx * push * 200 * held[b] / sum;
            now[a].y -= dy * push * 130 / DEPTH * held[a] / sum;
            now[b].y += dy * push * 130 / DEPTH * held[b] / sum;
          }
        }
      }
      const pull = 1 - Math.exp(-passed / 140);
      this.apart.forEach((off, p) => {
        off.x = lerp(off.x, clamp(now[p].x - spots[p].x, -190, 190), pull);
        off.y = lerp(off.y, clamp(now[p].y - spots[p].y, -190, 190), pull);
      });
    }

    /** How much to show of whoever kicked the air: more when others stand further up, so that their heads stay below the scoreboard. */
    closeUp(at, {x, y}, wide, ratio, covered) {
      let span = wide * 0.46;
      const others = this.apart.map((_, p) => at(p)).sort((a, b) => b.y - a.y);
      for (const other of others) {
        const top = other.y * DEPTH - HEAD;
        // Whoever is out of the picture, feet and all, does not need room.
        if (Math.abs(other.x - x) > span / 2 + 100 || other.y * DEPTH < y * DEPTH + 150 - span * (ratio - covered)) continue;
        span = Math.max(span, (y * DEPTH + 150 - top) / (ratio - covered));
      }
      return Math.min(span, wide * 0.7);
    }

    /** As close as shows the ball, the runners around it, and one row of the crowd. A keeper left alone may be out of sight. */
    framing(at, ball, ratio) {
      let [left, right, low] = [ball.x - 700, ball.x + 700, ball.y * DEPTH];
      for (let p = 0; p < 10; p++) {
        const {x, y} = at(p);
        if (Math.abs(x - ball.x) > (p % 5 ? 2300 : 1500)) continue;
        [left, right, low] = [Math.min(left, x - 220), Math.max(right, x + 220), Math.max(low, y * DEPTH)];
      }
      const span = clamp(Math.max(right - left, (low + 170 - ROW) * ratio), CLOSE, WIDE);
      return {span, x: clamp((left + right) / 2, ball.x - span * 0.36, ball.x + span * 0.36)};
    }

    /** Keeps the way of the ball in the last moments of the match. */
    follow({x, y, z}, jump, passed) {
      if (jump) this.trail = [];
      for (const spot of this.trail) spot.age += passed;
      this.trail = this.trail.filter(({age}) => age < 230);
      this.trail.push({x, y: y * DEPTH - BALL + 4 - z * 0.8, age: 0});
    }

    /** How long the crowd has been laughing at the last blunder, or -1. */
    laughter(events, step, ms) {
      let age = ms;
      for (let at = step; at >= Math.max(0, step - 4); at--) {
        const joke = events[at].incidents?.findLast(({type}) => type === "whiff" || type === "bump" || type === "own_goal");
        if (joke && age >= joke.tick * TICK) return age - joke.tick * TICK < LAUGH ? age - joke.tick * TICK : -1;
        if (at) age += lasting(events[at - 1]);
      }
      return -1;
    }

    crowd(c, now, phase, players, span, laugh, party) {
      const cheer = phase.name === "cheer" || party;
      const [left, right] = [this.camera.x - span / 2 - 100, this.camera.x + span / 2 + 100];
      for (let row = 0; row < 3; row++) {
        for (let i = 0; i < 26; i++) {
          const id = row * 40 + i, x = -2400 + i * 188 + (row % 2) * 90;
          if (chance(id) < 0.2 || x < left || x > right) continue;
          const wild = cheer ? 60 : 10;
          const hop = Math.abs(Math.sin(now / (cheer ? 130 : 420) + chance(id + 50) * 7)) * wild * (chance(id + 9) > 0.4 || cheer ? 1 : 0);
          // Two in three topple over laughing, and get up again.
          const fall = laugh >= 0 && chance(id + 33) < 0.66 ? (chance(id + 5) < 0.5 ? -1 : 1) * (1.45 * Math.min(ease(laugh / 260), ease((LAUGH - laugh) / 260)) + 0.12 * Math.sin(now / 45 + id)) : 0;
          octopus(c, x, -1510 + row * 105, 128, ["#f4b4bb", "#f7c6a3", "#c9b8ef", "#a9dcc9", "#f4b4bb"][Math.floor(chance(id + 70) * 5)], hop, fall);
          if (chance(id + 21) > 0.72) {
            const team = players[id % 2], wave = Math.sin(now / 240 + id) * 14;
            stroke(c, "#8a5a3c", 8, () => { c.moveTo(x + 50, -1540 + row * 105 - hop); c.lineTo(x + 62, -1670 + row * 105 - hop); });
            c.beginPath();
            c.moveTo(x + 62, -1670 + row * 105 - hop);
            c.lineTo(x + 140, -1645 + row * 105 - hop + wave);
            c.lineTo(x + 60, -1610 + row * 105 - hop);
            c.fillStyle = team.color;
            c.fill();
          }
        }
      }
    }

    player(c, {p, x, y, vx, vy, pace, pose, age, now, ball, players, scorer, party, hero, phase}) {
      const team = Math.floor(p / 5), number = p % 5 + 1, face = this.faces[p];
      const won = party ? party.includes(team) : scorer === team, lost = !won && (party || scorer >= 0);
      const jump = won ? Math.abs(Math.sin(now / 150 + p)) * (hero ? 150 : 85) : 0;
      disc(c, x, y * DEPTH, 78, 26, "rgba(20,60,50,.28)");
      if (pose === SLIDE || pace > 66 && pose === UP) {
        for (let i = 1; i < 4; i++) {
          const puff = (now / 260 + i / 3) % 1;
          disc(c, x - vx * (0.8 + puff * 2), y * DEPTH - vy * DEPTH * (0.8 + puff * 2) - puff * 30, 14 + puff * 22, 10 + puff * 16, `rgba(255,248,234,${0.5 * (1 - puff)})`);
        }
      }
      c.save();
      c.translate(x, y * DEPTH - jump);
      let turn = 0, mood = "ok", arms = false;
      const away = pose === SLIDE || pose === DIVE ? Math.sign(pose === DIVE ? ball.x - x || face : vx) || face : face;
      if (pose === SLIDE) { turn = -1.15 * away * ease(age / 160); mood = "wow"; }
      if (pose === DIVE) { turn = (ball.y < y ? -1 : 1) * 1.2 * ease(age / 140); mood = "wow"; arms = true; }
      if (pose === TUMBLE) { turn = -away * (1.5 * ease(age / 200) + (age < 420 ? Math.PI * 2 * ease(age / 420) : 0)); mood = "dizzy"; }
      if (pose === WHIFF) { turn = -away * 1.35 * ease(age / 240); mood = "dizzy"; }
      if (pose !== UP) c.translate(0, -34 * Math.min(1, age / 160) - (age < 420 && pose === TUMBLE ? Math.sin(Math.PI * age / 420) * 120 : 0));
      if (pose === UP) turn = clamp(vx / 80, -1, 1) * 0.16;
      if (won) { mood = "happy"; arms = true; }
      if (lost && pose === UP) mood = "sad";
      c.rotate(turn);
      if (hero && phase.name === "cheer") c.rotate(Math.PI * 2 * ease((phase.ms - 700) / 700));
      c.scale(TALL * face, TALL);
      robot(c, {color: players[team].color, number: String(number), mood, look: 0.6, run: this.runs[p], pace: pose === UP ? clamp(pace / 55, 0, 1.25) : 0, t: now, keeper: number === 1, arms, face});
      c.restore();
      if (pose === TUMBLE || pose === WHIFF) {
        for (let i = 0; i < 3; i++) {
          const a = now / 220 + i * 2.1;
          star(c, x + Math.cos(a) * 92, y * DEPTH - 205 + Math.sin(a) * 26, 22, GOLD);
        }
      }
    }

    ball(c, {x, y, z}) {
      disc(c, x, y * DEPTH, BALL - 2 + z / 30, 19 + z / 80, "rgba(20,60,50,.32)");
      const [tail] = this.trail, head = this.trail.at(-1);
      if (tail && Math.hypot(head.x - tail.x, head.y - tail.y) > 130) {
        this.trail.slice(1).forEach((spot, n) => {
          const p = 1 - spot.age / 230;
          stroke(c, `rgba(255,248,234,${0.6 * p})`, BALL * 1.5 * p, () => { c.moveTo(this.trail[n].x, this.trail[n].y); c.lineTo(spot.x, spot.y); });
        });
      }
      c.save();
      c.translate(x, y * DEPTH - BALL + 4 - z * 0.8);
      c.rotate(x / BALL);
      c.scale(BALL / 34, BALL / 34);
      disc(c, 0, 0, 34, 34, INK);
      disc(c, 0, 0, 30, 30, "#fffdf6");
      disc(c, 0, 0, 10, 10, "#f0808c");
      for (let i = 0; i < 5; i++) disc(c, Math.cos(i * 1.257) * 23, Math.sin(i * 1.257) * 23, 6, 6, "#f0808c");
      c.restore();
    }

    /** Where "踢空！" fits beside whoever fell, seen from there: the first place with the fewest others behind it. */
    static beside(frame, player) {
      const spot = (p) => [frame[4 + 3 * p], frame[5 + 3 * p] * DEPTH];
      const [x, y] = spot(player);
      const hidden = ([dx, dy]) => {
        let area = 0;
        for (let p = 0; p < 10; p++) {
          if (p === player) continue;
          const [px, py] = spot(p);
          const w = Math.min(x + dx + 150, px + 100) - Math.max(x + dx - 150, px - 100), h = Math.min(y + dy + 65, py) - Math.max(y + dy - 65, py - HEAD);
          if (w > 0 && h > 0) area += w * h;
        }
        return area;
      };
      const places = [[-490, -90], [490, -90], [-460, -300], [460, -300], [0, -400]];
      return places.reduce((best, place) => hidden(place) < hidden(best) ? place : best);
    }

    shouts(c, events, step, ms, rate, slow) {
      let age = ms;
      for (let at = step; at >= Math.max(0, step - 3); at--) {
        const event = events[at];
        for (const {type, tick, player} of event.incidents ?? []) {
          const old = (age - tick * TICK) / rate, LIFE = type === "whiff" ? 2200 : 1100;
          if (!SHOUTS[type] || old < 0 || old > LIFE || type === "tackle_miss" && old > 700) continue;
          const frame = event.frames[Math.min(tick, event.frames.length - 1)];
          const x = frame[4 + 3 * player] + this.apart[player].x, y = (frame[5 + 3 * player] + this.apart[player].y) * DEPTH;
          const pop = ease(old / 180), fade = 1 - ease((old - LIFE + 300) / 300);
          c.globalAlpha = fade;
          if (type === "bump") for (let i = 0; i < 7; i++) star(c, x + Math.cos(i * 0.9) * 170 * pop, y - 130 + Math.sin(i * 0.9) * 110 * pop, 24 * fade, i % 2 ? GOLD : "#fff8ea");
          const [dx, dy] = type === "whiff" ? Pitch.beside(event.frames.at(-1), player) : [0, -330 - 50 * pop];
          text(c, SHOUTS[type], x + dx, y + dy, ({tackle_miss: 84, whiff: 96}[type] ?? 112) * (0.6 + 0.4 * pop), type === "save" ? "#9ff3e6" : GOLD, "#3a1a30");
          c.globalAlpha = 1;
        }
        if (at > 0) age += slow ? events[at - 1].frames.length * TICK : lasting(events[at - 1]);
      }
    }

    confetti(c, ms, colors, W, H) {
      c.setTransform(1, 0, 0, 1, 0, 0);
      const size = Math.max(5, W / 170);
      for (let i = 0; i < 90; i++) {
        const fall = ms / (1400 + chance(i) * 1400) - chance(i + 300) * 0.35;
        if (fall < 0 || fall > 1.05) continue;
        c.save();
        c.translate(chance(i + 100) * W + Math.sin(ms / 260 + i) * size * 3, fall * H);
        c.rotate(ms / 200 + i);
        c.fillStyle = [...colors, GOLD, "#fff8ea", "#b9a7e8"][i % (3 + colors.length)];
        c.fillRect(-size / 2, -size / 4, size, size / 2);
        c.restore();
      }
    }

    // Scores change only once the ball is in the net on the screen.
    board(c, W, H, scene, phase) {
      const {events, step, players, small, since, ended} = scene;
      const event = events[step];
      const goal = goalOf(event);
      const position = event.position;
      const scores = goal && phase.name === "play" ? events[step - 1].position.scores : position.scores;
      const u = small ? W / 800 : W / 1920;
      c.save();
      c.scale(u, u);
      const w = W / u, h = H / u, mid = w / 2;
      const wide = small ? 270 : 420, high = small ? 62 : 76;
      box(c, mid - wide - 96, 20, 2 * wide + 192, high + 8, 40, "rgba(0,0,0,.25)");
      box(c, mid - wide - 96, 14, 2 * wide + 192, high + 8, 40, "#1b1838");
      players.forEach((player, team) => {
        const s = team ? 1 : -1;
        disc(c, mid + s * (wide + 58), 18 + high / 2, 22, 22, player.color);
        let size = small ? 30 : 36;
        c.font = `700 ${size}px ${FONT}`;
        while (size > 16 && c.measureText(player.name).width > wide - 130) c.font = `700 ${--size}px ${FONT}`;
        text(c, player.name, mid + s * (wide + 24), (player.note ? 10 : 20) + high / 2, size, CREAM, "", team ? "right" : "left");
        if (player.note) {
          let fine = small ? 17 : 19;
          c.font = `700 ${fine}px ${FONT}`;
          while (fine > 11 && c.measureText(player.note).width > wide - 130) c.font = `700 ${--fine}px ${FONT}`;
          text(c, player.note, mid + s * (wide + 24), 39 + high / 2, fine, "#b9a7e8", "", team ? "right" : "left");
        }
        const fresh = goal && phase.name === "cheer" && phase.ms < 600 && scores[team] !== events[step - 1].position.scores[team];
        text(c, String(scores[team]), mid + s * 100, 20 + high / 2, (small ? 46 : 56) * (fresh ? 1.5 - phase.ms / 1200 : 1), GOLD);
      });
      // The last event of a half already carries the clock of the next one.
      const before = events[step - 1]?.position ?? position;
      const seconds = Math.ceil(Math.max(0, before.left - Math.min(event.frames.length, Math.floor(since / TICK))) / 10);
      text(c, `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`, mid, 14 + high / 2, small ? 28 : 34, "#fff");
      text(c, before.half === 1 ? "上半場" : "下半場", mid, 40 + high / 2, small ? 17 : 19, "#b9a7e8");
      const banner = (words, size, y, age) => text(c, words, mid, y, size * (0.5 + 0.5 * ease(age / 220)), GOLD, "#3a1a30");
      if (phase.name === "cheer" && !ended) {
        const {type, player, other} = goal;
        const who = `${players[Math.floor(player / 5)].name} ${player % 5 + 1} 號`;
        const words = type === "own_goal" ? `${who} 踢進自己的球門` : type === "empty_goal" ? `${who}，守門員跑太遠了` : other >= 0 && other !== player ? `${who}，${other % 5 + 1} 號助攻` : who;
        // After a second it makes room for those who celebrate.
        const away = ease((phase.ms - 1000) / 350), shout = type === "own_goal" ? "烏龍球！" : "進球！";
        text(c, shout, mid, lerp(h * 0.34, high + (small ? 66 : 78), away), lerp((small ? 120 : 170) * (0.5 + 0.5 * ease(phase.ms / 220)), small ? 44 : 60, away), GOLD, "#3a1a30");
        if (away >= 1) text(c, words, mid, high + (small ? 108 : 130), small ? 26 : 34, CREAM, "#3a1a30");
      }
      if (phase.name === "slow") {
        c.globalAlpha = Math.min(1, phase.ms / 250);
        const [x, y, size] = small ? [w - 144, h - 86, 32] : [w - 184, h - 104, 40];
        box(c, x, y, small ? 110 : 150, small ? 56 : 68, 34, "#ff5b6b");
        text(c, "重播", x + (small ? 55 : 75), y + (small ? 28 : 35), size, "#fff");
        c.globalAlpha = 1;
      }
      const wipe = phase.name === "slow" && phase.ms < 260 ? 1 - phase.ms / 260 : phase.name === "back" ? ease(phase.ms / 350) : 0;
      if (wipe) {
        c.globalAlpha = wipe;
        c.fillStyle = "#1b1838";
        c.fillRect(0, 0, w, h);
        c.globalAlpha = 1;
        if (phase.name === "back" && !position.result) text(c, "回到中圈開球", mid, h / 2, small ? 44 : 60, CREAM);
      }
      if (event.incidents?.some(({type}) => type === "half_time") && phase.name === "play" && since > 500) {
        banner("中場休息", small ? 90 : 130, h * 0.45, since - 500);
        text(c, `${scores[0]} 比 ${scores[1]}`, mid, h * 0.45 + (small ? 84 : 116), small ? 46 : 60, CREAM, "#3a1a30");
      }
      if (ended) {
        const winner = position.winners?.[0];
        text(c, winner ? `${players[winner - 1].name} 獲勝！` : "平手！大家一起慶祝", mid, high + (small ? 74 : 100), small ? 50 : 76, GOLD, "#3a1a30");
      }
      c.restore();
    }
  }
  globalThis.FootballPitch = Pitch;
})();
