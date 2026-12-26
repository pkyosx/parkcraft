// Draws a battle of 100 characters and their ten captains on one canvas. What it
// shows follows from the events up to the current step and the time since then,
// so every viewer sees the same. Sprites are drawn once per size and then copied.
window.ArmiesField = (() => {
  const WIDTH = 23, HEIGHT = 15, UNITS = 10, SQUAD = 5, TEAM = 5, ROUNDS = 30, FINALE = 10;
  // Rows around the field that nobody can enter, or a flag in the first row would look cut off.
  const EDGE = 1, TALL = HEIGHT + EDGE * 2;
  const TEAMS = [null,
    {name: "珊瑚隊", main: "#ff7d6b", dark: "#b83a35", soft: "#ffd3c9", deep: "#e0503f"},
    {name: "海浪隊", main: "#46bdf0", dark: "#176a9e", soft: "#c9ecfb", deep: "#1f86c4"}];
  const KINDS = {
    shark: {name: "鯊魚", price: 7, hp: 11}, star: {name: "海星", price: 6, hp: 5}, shrimp: {name: "水槍蝦", price: 5, hp: 5},
    puffer: {name: "河豚", price: 4, hp: 14}, flyfish: {name: "飛魚", price: 3, hp: 7}};
  const STOCK = 4, CROWD = 4;
  // Milliseconds of a round: everybody moves, then acts, then bubbles rise.
  const MOVE = 1500, ACT = 1600, HIT = 2700, POP = 2400, DONE = 4100;
  const FONT = '"Octo Sans", "PingFang TC", "Noto Sans TC", "Microsoft JhengHei", sans-serif';
  const TAU = Math.PI * 2;
  const clamp = (x) => Math.max(0, Math.min(1, x));
  const smooth = (x) => { x = clamp(x); return x * x * (3 - 2 * x); };
  const mix = (a, b, t) => a + (b - a) * t;
  const teamOf = (index) => index < TEAM * UNITS ? 1 : 2;
  const teamOfSeat = (seat) => seat > TEAM ? 2 : 1;

  function eyes(c, x, y, r, gap) {
    for (const side of gap ? [0, gap] : [0]) {
      c.fillStyle = "#fff"; c.beginPath(); c.arc(x + side, y, r, 0, TAU); c.fill();
      c.fillStyle = "#26364d"; c.beginPath(); c.arc(x + side + r * .25, y + r * .1, r * .6, 0, TAU); c.fill();
      c.fillStyle = "#fff"; c.beginPath(); c.arc(x + side + r * .45, y - r * .2, r * .22, 0, TAU); c.fill();
    }
  }

  function shape(c, fill, line, path) {
    c.beginPath();
    // A rounded box is closed already; closing it again leaves a dot in its corner.
    if (path() !== true) c.closePath();
    c.fillStyle = fill; c.fill();
    c.strokeStyle = line; c.lineWidth = .05; c.lineJoin = "round"; c.stroke();
  }

  // Each creature faces right in a box from -0.5 to 0.5.
  const creatures = {
    shark(c, t) {
      shape(c, t.main, t.dark, () => { c.moveTo(-.3, 0); c.lineTo(-.52, -.26); c.lineTo(-.44, 0); c.lineTo(-.52, .24); });
      shape(c, t.main, t.dark, () => { c.moveTo(-.14, -.2); c.lineTo(-.06, -.5); c.lineTo(.16, -.2); });
      shape(c, t.main, t.dark, () => c.ellipse(.02, 0, .44, .27, 0, 0, TAU));
      c.fillStyle = "#fff"; c.beginPath(); c.ellipse(.06, .12, .33, .12, 0, 0, TAU); c.fill();
      c.strokeStyle = t.dark; c.lineWidth = .035; c.beginPath(); c.moveTo(.16, .1); c.lineTo(.22, .15); c.lineTo(.27, .09); c.lineTo(.32, .13); c.lineTo(.36, .07); c.stroke();
      eyes(c, .2, -.07, .075);
    },
    puffer(c, t) {
      c.fillStyle = t.dark;
      for (let i = 0; i < 12; i++) {
        const a = i / 12 * TAU;
        c.beginPath(); c.moveTo(Math.cos(a) * .5, Math.sin(a) * .5);
        c.lineTo(Math.cos(a + .2) * .38, Math.sin(a + .2) * .38); c.lineTo(Math.cos(a - .2) * .38, Math.sin(a - .2) * .38); c.fill();
      }
      shape(c, t.main, t.dark, () => c.arc(0, 0, .4, 0, TAU));
      c.fillStyle = "#fff"; c.beginPath(); c.ellipse(.04, .17, .3, .19, 0, 0, TAU); c.fill();
      eyes(c, .04, -.1, .09, .2);
      c.fillStyle = t.dark; c.beginPath(); c.ellipse(.16, .06, .05, .035, 0, 0, TAU); c.fill();
    },
    shrimp(c, t) {
      c.strokeStyle = t.dark; c.lineWidth = .035;
      c.beginPath(); c.moveTo(.14, -.3); c.quadraticCurveTo(.3, -.52, .46, -.42); c.moveTo(.12, -.3); c.quadraticCurveTo(.1, -.5, -.06, -.48); c.stroke();
      shape(c, t.main, t.dark, () => { c.arc(-.02, -.02, .34, -1.1, 2.5); c.quadraticCurveTo(-.2, .02, -.02, -.02); });
      shape(c, t.main, t.dark, () => c.arc(.08, -.18, .2, 0, TAU));
      shape(c, "#ffd45e", "#b7831c", () => (c.roundRect(.12, .02, .38, .14, .05), true));
      eyes(c, .13, -.21, .075);
    },
    star(c, t) {
      shape(c, t.main, t.dark, () => {
        for (let i = 0; i < 10; i++) {
          const a = -Math.PI / 2 + i * TAU / 10, r = i % 2 ? .27 : .5;
          c.lineTo(Math.cos(a) * r, Math.sin(a) * r);
        }
      });
      eyes(c, -.08, -.03, .07, .17);
      c.fillStyle = "#fff"; c.beginPath(); c.moveTo(0, .27); c.bezierCurveTo(-.17, .15, -.09, .05, 0, .13); c.bezierCurveTo(.09, .05, .17, .15, 0, .27); c.fill();
    },
    flyfish(c, t) {
      shape(c, t.main, t.dark, () => { c.moveTo(-.24, 0); c.lineTo(-.48, -.18); c.lineTo(-.4, 0); c.lineTo(-.48, .18); });
      shape(c, t.main, t.dark, () => c.ellipse(.04, .02, .34, .16, 0, 0, TAU));
      shape(c, t.soft, t.dark, () => { c.moveTo(.12, -.04); c.quadraticCurveTo(-.1, -.5, -.34, -.42); c.quadraticCurveTo(-.2, -.2, -.1, -.02); });
      eyes(c, .22, -.03, .065);
    },
  };

  function flagZone(c, x, y, holder) {
    const team = TEAMS[holder];
    c.fillStyle = team ? team.main : "#fffaf0"; c.globalAlpha = team ? .66 : .5;
    c.beginPath(); c.roundRect(x - 1.5, y - 1.5, 3, 3, .5); c.fill();
    c.globalAlpha = 1; c.strokeStyle = team ? team.dark : "#c9a45c"; c.lineWidth = team ? .16 : .09;
    c.stroke();
  }

  function flag(c, x, y, holder, wave) {
    // Near the upper edge the whole flag stands a little lower.
    y = Math.max(y, 2.1);
    const team = TEAMS[holder];
    c.lineCap = "round"; c.strokeStyle = "#fff"; c.lineWidth = .24;
    c.beginPath(); c.moveTo(x - .45, y + .3); c.lineTo(x - .45, y - 1.7); c.stroke();
    c.strokeStyle = "#7a4c2c"; c.lineWidth = .13; c.stroke();
    c.beginPath(); c.moveTo(x - .4, y - 1.72);
    c.quadraticCurveTo(x + .15, y - 1.95 + wave * .1, x + .85, y - 1.6 + wave * .14);
    c.quadraticCurveTo(x + .4, y - 1.2 + wave * .08, x - .4, y - .88); c.closePath();
    c.fillStyle = team ? team.deep : "#fff"; c.strokeStyle = "#fff"; c.lineWidth = .14; c.stroke(); c.fill();
    if (!team) { c.strokeStyle = "#c9a45c"; c.lineWidth = .05; c.stroke(); }
  }

  // A captain is a small robot; box of 1 by 1.1 around the origin, feet at .5.
  function captain(c, team, mood, time, chosen) {
    const t = TEAMS[team], jump = mood === "cheer" ? Math.abs(Math.sin(time * 7)) * .12 : 0;
    const shake = mood === "worry" ? Math.sin(time * 30) * .012 : 0;
    c.save(); c.translate(shake, -jump);
    if (team === 2) c.scale(-1, 1);
    c.lineCap = "round"; c.lineJoin = "round";
    c.strokeStyle = t.dark; c.lineWidth = .075;
    const up = mood === "cheer" ? -.2 : mood === "shout" ? -.1 : .34;
    c.beginPath(); c.moveTo(-.2, .24); c.lineTo(-.4, mood === "worry" ? .05 : mood === "shout" ? .34 : up); c.moveTo(.2, .24); c.lineTo(.42, mood === "worry" ? .05 : up); c.stroke();
    shape(c, t.deep, t.dark, () => (c.roundRect(-.22, .12, .44, .36, .12), true));
    c.strokeStyle = t.dark; c.lineWidth = .04; c.beginPath(); c.moveTo(0, -.4); c.lineTo(0, -.52); c.stroke();
    c.fillStyle = "#ffd45e"; c.beginPath(); c.arc(0, -.54, .055, 0, TAU); c.fill();
    shape(c, chosen ? "#fff3c4" : "#f7f2ff", t.dark, () => (c.roundRect(-.36, -.42, .72, .56, .2), true));
    shape(c, "#2b1c57", "#2b1c57", () => (c.roundRect(-.28, -.32, .56, .36, .14), true));
    const blink = Math.sin(time * 1.3 + team) > .985;
    c.fillStyle = t.soft; c.strokeStyle = t.soft; c.lineWidth = .05;
    if (mood === "cheer") {
      c.beginPath(); c.arc(-.12, -.15, .06, Math.PI, 0); c.moveTo(.06, -.15); c.arc(.12, -.15, .06, Math.PI, 0, false); c.stroke();
    } else if (blink) {
      c.beginPath(); c.moveTo(-.17, -.17); c.lineTo(-.07, -.17); c.moveTo(.07, -.17); c.lineTo(.17, -.17); c.stroke();
    } else {
      c.beginPath(); c.arc(-.12, -.17, .055, 0, TAU); c.arc(.12, -.17, .055, 0, TAU); c.fill();
    }
    if (mood === "shout" || mood === "cheer") { c.beginPath(); c.ellipse(0, -.04, .07, .055, 0, 0, TAU); c.fill(); }
    else if (mood === "worry") { c.lineWidth = .035; c.beginPath(); c.arc(0, .01, .05, Math.PI * 1.15, Math.PI * 1.85); c.stroke(); }
    else { c.lineWidth = .035; c.beginPath(); c.arc(0, -.07, .05, .2, Math.PI - .2); c.stroke(); }
    if (mood === "worry") { c.fillStyle = "#9fe3ff"; c.beginPath(); c.ellipse(.33, -.4 + (time * .5 % 1) * .14, .035, .055, 0, 0, TAU); c.fill(); }
    c.restore();
  }

  function octopus(c, time) {
    const bob = Math.sin(time * 5) * .02;
    c.save(); c.translate(0, bob);
    c.fillStyle = "#a77bf0"; c.strokeStyle = "#5b34a8"; c.lineWidth = .04;
    for (let i = 0; i < 4; i++) { c.beginPath(); c.ellipse(-.3 + i * .2, .3 + Math.sin(time * 6 + i) * .02, .1, .14, 0, 0, TAU); c.fill(); c.stroke(); }
    c.beginPath(); c.ellipse(0, -.05, .42, .4, 0, 0, TAU); c.fill(); c.stroke();
    eyes(c, -.17, -.06, .1, .3);
    c.fillStyle = "#5b34a8"; c.beginPath(); c.ellipse(0, .13, .06, .05, 0, 0, TAU); c.fill();
    c.fillStyle = "#ff9fc6"; c.beginPath(); c.ellipse(-.3, .1, .06, .035, 0, 0, TAU); c.ellipse(.3, .1, .06, .035, 0, 0, TAU); c.fill();
    c.restore();
  }

  /** Our own scripts can sit in several places, which then get a number. */
  // The same number as on the buttons for cheering.
  function labels(players) {
    const names = players.map(({name}) => name);
    return names.map((name, at) => names.indexOf(name) === names.lastIndexOf(name) ? name : `${name} ${at + 1} 號`);
  }

  // squads lists what each seat has picked, by seat from 1.
  function squadsOf(events, step) {
    const squads = Array.from({length: 11}, () => []);
    for (let i = 0; i <= step; i++) if (events[i].action === "pick") squads[events[i].seat].push(events[i].kind);
    return squads;
  }

  // The places in which the server puts the squads at the start.
  function placeOf(seat, index) {
    const top = (seat - 1) % TEAM * 3 + 1, i = index % SQUAD;
    let x = 4 - 2 * Math.floor(index / SQUAD), y = top + i;
    if (i >= 3) x--, y = top + (i - 3) * 2;
    return [teamOfSeat(seat) === 2 ? WIDTH + 1 - x : x, y];
  }

  const side = (points) => Math.sign(points[0] - points[1]);

  /** What the octopus has to say about a step, from what viewers have seen. */
  function remark(events, step) {
    const event = events[step], round = event?.round;
    if (event?.action === "start") return "先搶角色！好角色數量有限";
    if (!round) return "";
    const {points, winning_team: winner, result} = event.position;
    if (result) return winner ? `${TEAMS[winner].name}獲勝！大家打得真精彩` : "平手！兩隊一起慶祝";
    const before = events.slice(0, step).findLast(({position}) => side(position.points))?.position.points;
    const lead = side(points);
    if (before && lead && lead !== side(before)) return `${TEAMS[lead > 0 ? 1 : 2].name}反超了！`;
    if (round.popped.length >= CROWD) return `一口氣 ${round.popped.length} 個泡泡！`;
    if (round.number === 1) return "兩軍出發，搶旗子！";
    if (round.number === ROUNDS - FINALE) return `最後 ${FINALE} 回合，旗子一支算 3 分！`;
    for (const team of [1, 2]) {
      const all = ({position}) => position.holders?.every((holder) => holder === team);
      if (all(event) && !all(events[step - 1])) return `${TEAMS[team].name}三支旗子全拿！`;
    }
    return "";
  }

  /** One sentence that tells a step to those who cannot see it. */
  function describe(event, names) {
    if (event.action === "start") return "兩隊準備輪流選角色";
    if (event.action === "pick") return `${names[event.seat - 1]}（${TEAMS[teamOfSeat(event.seat)].name}）選了 5 隻${KINDS[event.kind]?.name ?? event.kind}`;
    const {round, position} = event, lost = [0, 0];
    for (const id of round.popped) lost[teamOf(id - 1) - 1]++;
    const parts = [1, 2].map((team) => {
      const flags = round.holders.filter((holder) => holder === team).length;
      const did = [lost[2 - team] && `把 ${lost[2 - team]} 個對手變成泡泡`, flags && `占住 ${flags} 支旗子`].filter(Boolean);
      return did.length ? `${TEAMS[team].name}${did.join("，")}` : "";
    }).filter(Boolean);
    const [a, b] = position.points;
    return `第 ${round.number} 回合：${parts.length ? parts.join("；") : "兩隊都沒有得分"}。珊瑚隊 ${a} 分，海浪隊 ${b} 分`;
  }

  return class ArmiesField {
    static TEAMS = TEAMS;
    static remark = remark;
    static describe = describe;
    static labels = labels;
    /** When the characters act, when bubbles rise and flags change hands, and when the result of a round is on the screen, in milliseconds. */
    static ACT = ACT;
    static POP = POP;
    static DONE = DONE;

    constructor(canvas) {
      this.canvas = canvas;
      this.c = canvas.getContext("2d");
      this.spots = [];
      this.key = "";
    }

    /** Height that suits a width. */
    static heightFor(width, small) { return Math.round(small ? width * 1.36 + 34 : width * 9 / 16); }

    resize(width, height) {
      const density = Math.min(window.devicePixelRatio || 1, 2), key = [width, height, density].join();
      if (key === this.key || !width) return;
      this.key = key;
      Object.assign(this, {width, height, density});
      this.canvas.width = Math.round(width * density); this.canvas.height = Math.round(height * density);
      this.sprites = null;
    }

    layout(small, bare) {
      const {width: w, height: h} = this;
      if (bare) return {cell: w / WIDTH, x: 0, y: 0};
      if (small) {
        const cell = w / WIDTH, row = (h - 98 - cell * TALL) / 2;
        return {cell, x: 0, y: 58 + row, bar: {x: 10, y: 24, w: w - 20, h: 26, size: 15}, seat: (n) => {
          const i = (n - 1) % TEAM;
          return {x: (i + .5) * w / TEAM, y: teamOfSeat(n) === 1 ? 58 + row / 2 : h - row / 2, size: Math.min(row * .56, w / TEAM * .7), w: w / TEAM, h: row};
        }};
      }
      const top = h * .115, cell = (h - top - h * .02) / TALL, x = (w - cell * WIDTH) / 2, tall = cell * TALL / TEAM;
      return {cell, x, y: top, bar: {x, y: h * .045, w: cell * WIDTH, h: h * .052, size: h * .032}, seat: (n) => ({
        x: teamOfSeat(n) === 1 ? x / 2 : w - x / 2, y: top + ((n - 1) % TEAM + .5) * tall, size: Math.min(tall * .56, x * .5), w: x, h: tall})};
    }

    prepare(cell) {
      if (this.sprites) return;
      const scale = cell * this.density, buffer = (w, h, draw) => {
        const layer = document.createElement("canvas");
        layer.width = Math.ceil(w); layer.height = Math.ceil(h);
        draw(layer.getContext("2d"));
        return layer;
      };
      this.sprites = {};
      // Larger than needed, so that characters stay sharp while the view is close.
      const box = scale * 1.2 * 1.6;
      for (const kind of Object.keys(creatures)) for (const team of [1, 2]) {
        this.sprites[kind + team] = buffer(box, box, (s) => {
          s.translate(box / 2, box / 2); s.scale(box / 1.2 * (team === 1 ? 1 : -1), box / 1.2);
          creatures[kind](s, TEAMS[team]);
        });
      }
      this.ground = buffer(scale * WIDTH, scale * TALL, (s) => {
        s.scale(scale, scale); s.translate(0, EDGE);
        const sea = s.createLinearGradient(0, -EDGE, 0, HEIGHT + EDGE);
        sea.addColorStop(0, "#8fe6e0"); sea.addColorStop(1, "#55c6d8");
        s.fillStyle = sea; s.fillRect(0, -EDGE, WIDTH, TALL);
        for (const [x, color] of [[-1, "#ffcdbf"], [WIDTH - 4.5, "#a9dcf8"]]) {
          s.fillStyle = color; s.globalAlpha = .9; s.beginPath(); s.roundRect(x, -EDGE - .5, 5.5, TALL + 1, 1.4); s.fill();
        }
        s.globalAlpha = 1;
        s.fillStyle = "#fdf0c8"; s.beginPath(); s.ellipse(WIDTH / 2, HEIGHT / 2, 4.4, TALL / 2 + .7, 0, 0, TAU); s.fill();
        s.fillStyle = "#f9e6b4"; s.beginPath(); s.ellipse(WIDTH / 2, HEIGHT / 2, 3.5, TALL / 2 - .1, 0, 0, TAU); s.fill();
        s.fillStyle = "rgba(255,255,255,.15)";
        for (let y = -EDGE; y < HEIGHT + EDGE; y++) for (let x = Math.abs(y % 2); x < WIDTH; x += 2) s.fillRect(x, y, 1, 1);
      });
    }

    text(words, x, y, size, {color = "#fff", align = "center", weight = 700, fit = 0, least = size} = {}) {
      const {c} = this;
      const font = () => { c.font = `${weight} ${size}px ${FONT}`; };
      for (font(); fit && size > least && c.measureText(words).width > fit; font()) size--;
      c.textAlign = align; c.textBaseline = "middle"; c.fillStyle = color;
      while (fit && words.length > 1 && c.measureText(words).width > fit) words = words.replace(/…?$/, "").slice(0, -1) + "…";
      c.fillText(words, x, y);
    }

    /** Where viewers look: everything, or closer to where many bubbles rise. */
    camera(events, step, since) {
      const target = (event) => {
        const popped = event?.round?.popped ?? [];
        if (popped.length < CROWD) return null;
        const at = popped.map((id) => event.position.units[id - 1]);
        const middle = (n) => at.map((u) => u[n]).sort((a, b) => a - b)[at.length >> 1] - .5;
        return {x: middle(0), y: middle(1)};
      };
      const now = target(events[step]), last = target(events[step - 1]);
      const near = Math.max(now ? smooth((since - 1100) / 700) : 0, last && !now ? 1 - smooth(since / 700) : 0);
      const spot = now ?? last;
      const zoom = 1 + near * .6, half = [WIDTH / 2 / zoom, TALL / 2 / zoom];
      const at = (value, n, size, edge) => Math.max(half[n] - edge, Math.min(size + edge - half[n], mix(size / 2, value, near)));
      return {zoom, left: at(spot?.x ?? 0, 0, WIDTH, 0) - half[0], top: at(spot?.y ?? 0, 1, HEIGHT, EDGE) - half[1]};
    }

    /**
     * events up to step are known; since is the time in milliseconds since the
     * step began, now any clock for idle motion, chosen a seat to point out and
     * bare leaves out everything but the field.
     */
    draw({events, step, since, now, still, small, ended, players, chosen = 0, line, bare}) {
      const {c, density} = this, event = events[step];
      if (!this.width) return;
      const time = still ? 0 : now / 1000;
      if (still) since = 1e6;
      const place = this.layout(small, bare);
      this.prepare(place.cell);
      c.setTransform(density, 0, 0, density, 0, 0);
      const night = c.createLinearGradient(0, 0, 0, this.height);
      night.addColorStop(0, "#3a2478"); night.addColorStop(1, "#22154d");
      c.fillStyle = night; c.fillRect(0, 0, this.width, this.height);
      const squads = squadsOf(events, step);
      const fielded = Boolean(event?.position.units);
      const before = event?.round ? events[step - 1].position : event?.position;

      c.save();
      c.beginPath(); c.roundRect(place.x, place.y, place.cell * WIDTH, place.cell * TALL, small || bare ? 0 : 14); c.clip();
      const view = still ? {zoom: 1, left: 0, top: -EDGE} : this.camera(events, step, since);
      c.translate(place.x, place.y); c.scale(place.cell * view.zoom, place.cell * view.zoom); c.translate(-view.left, -view.top);
      c.drawImage(this.ground, 0, -EDGE, WIDTH, TALL);
      const flags = event?.position.flags ?? [], holders = (since > POP ? event : {position: before})?.position?.holders ?? [];
      flags.forEach(({x, y}, i) => flagZone(c, x - .5, y - .5, holders[i]));
      if (fielded) this.battle(event, before, squads, since, time, chosen);
      else this.draft(event, squads, since, time, chosen);
      flags.forEach(({x, y}, i) => flag(c, x - .5, y - .5, holders[i], Math.sin(time * 3 + i)));
      c.restore();
      if (event && !fielded) this.market(place, events, step, squads, small);

      if (bare) return;
      this.score(place, event, before, since, small);
      this.captains(place, events, step, squads, since, time, still, ended, players, chosen, small);
      const words = line ?? (event && (since > (event.round && event.round.number > 1 ? POP : 0) || still) ? remark(events, step) : "");
      if (words) this.host(place, words, time, small);
      if (ended && event?.position.result && !still) this.confetti(event.position.winning_team, time);
    }

    character(kind, team, x, y, alpha = 1, side = 1.2) {
      this.c.globalAlpha = alpha;
      this.c.drawImage(this.sprites[kind + team], x - side / 2, y - side / 2, side, side);
      this.c.globalAlpha = 1;
    }

    shadows(spots) {
      const {c} = this;
      c.fillStyle = "rgba(38,54,77,.17)"; c.beginPath();
      for (const {x, y} of spots) { c.moveTo(x + .36, y + .42); c.ellipse(x, y + .42, .36, .12, 0, 0, TAU); }
      c.fill();
    }

    /** New squads drop into their places while the captains pick. */
    draft(event, squads, since, time, chosen) {
      const spots = [];
      squads.forEach((kinds, seat) => kinds.forEach((kind, nth) => {
        const fresh = event.action === "pick" && event.seat === seat && nth === kinds.length - 1;
        for (let i = 0; i < SQUAD; i++) {
          const [x, y] = placeOf(seat, nth * SQUAD + i), fall = fresh ? smooth((since - i * 90) / 450) : 1;
          if (fall > 0) spots.push({kind, seat, x: x - .5, y: y - .5, lift: (1 - fall) * 3 + (fresh ? 0 : Math.abs(Math.sin(time * 3 + seat)) * .06), fall});
        }
      }));
      this.shadows(spots);
      for (const s of spots.sort((a, b) => a.y - b.y)) this.character(s.kind, teamOfSeat(s.seat), s.x, s.y - s.lift, chosen && chosen !== s.seat ? .35 : s.fall);
    }

    battle(event, before, squads, since, time, chosen) {
      const {c} = this, round = event.round, after = event.position.units, old = before?.units ?? after;
      const kinds = squads.slice(1).flatMap((pair) => pair.flatMap((kind) => Array(SQUAD).fill(kind)));
      const go = round ? smooth(since / MOVE) : 1, act = round ? clamp((since - ACT) / (HIT - ACT)) : 1, pop = clamp((since - POP) / (DONE - POP));
      const bounced = new Set(round?.bounced), aim = new Map(), struck = new Set();
      for (const {from, to, amount} of round?.hits ?? []) {
        aim.set(from - 1, to - 1);
        if (amount > 0) struck.add(to - 1);
      }
      const spots = after.map(([x, y], i) => {
        const [fx, fy] = old[i], far = Math.hypot(x - fx, y - fy), hop = Math.sin(go * Math.PI);
        const push = bounced.has(i + 1) ? hop * .32 * (teamOf(i) === 1 ? 1 : -1) : 0;
        return {x: mix(fx, x, go) - .5 + push, y: mix(fy, y, go) - .5, lift: hop * Math.min(.5, far * .2)};
      });
      const alive = spots.map((_, i) => i).filter((i) => old[i][2] > 0);
      this.shadows(alive.filter((i) => after[i][2] > 0 || pop === 0).map((i) => spots[i]));
      if (chosen) {
        c.fillStyle = "rgba(255,226,94,.9)"; c.beginPath();
        for (const i of alive) if (Math.floor(i / UNITS) === chosen - 1 && (after[i][2] > 0 || pop < .3)) { const {x, y} = spots[i]; c.moveTo(x + .56, y); c.arc(x, y, .56, 0, TAU); }
        c.fill();
      }
      alive.sort((a, b) => spots[a].y - spots[b].y);
      const bubbles = [];
      for (const i of alive) {
        const {x, y, lift} = spots[i], lost = after[i][2] <= 0, target = aim.get(i);
        if (lost && pop > 0) { bubbles.push(i); continue; }
        let px = x, py = y - lift + Math.sin(time * 4 + i) * .03;
        if (target !== undefined && act > 0 && act < 1 && kinds[i] !== "shrimp" && kinds[i] !== "star") {
          const to = spots[target], length = Math.hypot(to.x - x, to.y - y) || 1, push = Math.sin(act * Math.PI) * .3;
          px += (to.x - x) / length * push; py += (to.y - y) / length * push;
        }
        if (struck.has(i) && act > .5 && act < 1) px += Math.sin(act * 60) * .05;
        this.character(kinds[i], teamOf(i), px, py, chosen && Math.floor(i / UNITS) !== chosen - 1 ? .4 : 1);
        const hp = act < .6 ? old[i][2] : after[i][2], full = KINDS[kinds[i]].hp;
        if (hp < full && hp > 0) {
          c.fillStyle = "rgba(34,21,77,.55)"; c.fillRect(px - .36, py + .43, .72, .14);
          c.fillStyle = "#fff"; c.fillRect(px - .33, py + .46, .66 * hp / full, .08);
        }
      }
      if (act > 0 && act < 1) for (const {from, to, amount} of round.hits) this.strike(spots[from - 1], spots[to - 1], amount, kinds[from - 1], act);
      if (pop < 1) for (const i of bubbles) this.bubble(kinds[i], teamOf(i), spots[i], pop, i);
    }

    strike(a, b, amount, kind, act) {
      const {c} = this;
      if (amount < 0) {
        const t = smooth(act), x = mix(a.x, b.x, t), y = mix(a.y, b.y, t) - Math.sin(t * Math.PI) * .5;
        c.fillStyle = "#ff8fb1"; c.strokeStyle = "#fff"; c.lineWidth = .06;
        c.beginPath(); c.moveTo(x, y + .2); c.bezierCurveTo(x - .36, y - .08, x - .14, y - .32, x, y - .1); c.bezierCurveTo(x + .14, y - .32, x + .36, y - .08, x, y + .2); c.stroke(); c.fill();
      } else if (kind === "shrimp") {
        const head = clamp(act * 1.8), tail = clamp(act * 1.8 - .45);
        c.lineCap = "round"; c.beginPath(); c.moveTo(mix(a.x, b.x, tail), mix(a.y, b.y, tail)); c.lineTo(mix(a.x, b.x, head), mix(a.y, b.y, head));
        c.strokeStyle = "#2f9fd8"; c.lineWidth = .2; c.stroke(); c.strokeStyle = "#eafaff"; c.lineWidth = .11; c.stroke();
      } else if (act > .4 && act < .85) {
        const x = mix(a.x, b.x, .6), y = mix(a.y, b.y, .6), r = .18 + (act - .4) * .6;
        c.strokeStyle = "#fffbe0"; c.lineWidth = .08; c.lineCap = "round"; c.beginPath();
        for (let k = 0; k < 6; k++) { const g = k / 6 * TAU + .3; c.moveTo(x + Math.cos(g) * r * .5, y + Math.sin(g) * r * .5); c.lineTo(x + Math.cos(g) * r, y + Math.sin(g) * r); }
        c.stroke();
      }
    }

    bubble(kind, team, {x, y}, pop, i) {
      const {c} = this, rise = pop * pop * 3.2, px = x + Math.sin(pop * 7 + i) * .2, py = y - rise, alpha = 1 - smooth((pop - .6) / .4), r = .66 * smooth(pop * 5);
      this.character(kind, team, px, py, alpha, 1.05);
      c.globalAlpha = alpha;
      c.fillStyle = "rgba(214,245,255,.45)"; c.strokeStyle = "#fff"; c.lineWidth = .06;
      c.beginPath(); c.arc(px, py, r, 0, TAU); c.fill(); c.stroke();
      c.fillStyle = "#fff"; c.beginPath(); c.ellipse(px - r * .4, py - r * .45, .13, .075, -.7, 0, TAU); c.fill();
      c.globalAlpha = 1;
    }

    /** What is left to pick, between the two sides. */
    market(place, events, step, squads, small) {
      const {c} = this, unit = small ? place.cell * 1.55 : place.cell, w = unit * 9.6, row = unit * (small ? 1.6 : 2), h = row * 5 + unit * 2.1;
      const x = place.x + place.cell * WIDTH / 2 - w / 2, y = place.y + (place.cell * TALL - h) / 2;
      c.fillStyle = "rgba(43,28,87,.94)"; c.beginPath(); c.roundRect(x, y, w, h, unit * .6); c.fill();
      this.text("搶角色", x + w / 2, y + unit * 1.1, unit * .95);
      Object.entries(KINDS).forEach(([kind, {name, price}], i) => {
        const at = y + unit * 2.1 + (i + .4) * row, used = squads.flat().filter((other) => other === kind).length;
        const left = kind === "flyfish" ? Infinity : STOCK - used, size = unit * 1.75;
        c.globalAlpha = left ? 1 : .35;
        c.drawImage(this.sprites[kind + 1], x + unit * .35, at - size / 2, size, size);
        this.text(name, x + unit * 2.3, at, unit * .74, {align: "left"});
        this.text(`${price} 貝殼`, x + unit * 6.5, at, unit * .58, {color: "#ffd45e", align: "right"});
        this.text(left === Infinity ? "不限" : left ? `剩 ${left} 隊` : "搶光了", x + w - unit * .4, at, unit * .58, {color: "#d9ccff", align: "right"});
        c.globalAlpha = 1;
      });
    }

    score({bar}, event, before, since, small) {
      const {c} = this, position = event?.position, count = event?.round ? smooth((since - POP) / 900) : 1;
      const points = (position?.points ?? [0, 0]).map((value, i) => Math.round(mix(before?.points[i] ?? value, value, count)));
      const total = points[0] + points[1], share = total ? Math.max(.14, Math.min(.86, points[0] / total)) : .5;
      const round = position?.phase === "picking" || !position ? "搶角色" : `第 ${event.round?.number ?? 1} / ${ROUNDS} 回合`;
      const triple = (event?.round?.number ?? 0) > ROUNDS - FINALE;
      if (small) this.text(triple ? `${round}・旗子 3 分` : round, this.width / 2, 12, 13, {color: triple ? "#ffd45e" : "#d9ccff"});
      else this.text(triple ? `${round}・旗子算 3 分` : round, this.width / 2, bar.y - bar.h * .35 , bar.size * .72, {color: triple ? "#ffd45e" : "#d9ccff"});
      const top = small ? bar.y : bar.y + bar.h * .12;
      c.save(); c.beginPath(); c.roundRect(bar.x, top, bar.w, bar.h, bar.h / 2); c.clip();
      c.fillStyle = TEAMS[1].deep; c.fillRect(bar.x, top, bar.w * share, bar.h);
      c.fillStyle = TEAMS[2].deep; c.fillRect(bar.x + bar.w * share, top, bar.w * (1 - share), bar.h);
      c.fillStyle = "#fff"; c.fillRect(bar.x + bar.w * share - 2, top, 4, bar.h);
      c.restore();
      this.text(small ? `珊瑚 ${points[0]}` : `珊瑚隊  ${points[0]}`, bar.x + bar.h * .5, top + bar.h * .54, bar.size, {align: "left"});
      this.text(small ? `${points[1]} 海浪` : `${points[1]}  海浪隊`, bar.x + bar.w - bar.h * .5, top + bar.h * .54, bar.size, {align: "right"});
    }

    captains(place, events, step, squads, since, time, still, ended, players, chosen, small) {
      const {c} = this, event = events[step], round = event?.round, names = labels(players);
      this.spots = [];
      for (let seat = 1; seat <= TEAM * 2; seat++) {
        const at = place.seat(seat), team = teamOfSeat(seat), from = (seat - 1) * UNITS;
        this.spots.push({seat, ...at});
        const units = event?.position.units, own = (list) => list.filter((id) => Math.floor((id - 1) / UNITS) === seat - 1).length;
        const left = units ? units.slice(from, from + UNITS).filter(([, , hp]) => hp > 0).length : squads[seat].length * SQUAD;
        const turn = event?.action !== "round" && !units && event?.position.seat === seat && since > 900;
        let mood = "calm";
        if (ended && event?.position.result) mood = event.position.winning_team === 3 - team ? "calm" : "cheer";
        else if (round && since > POP) {
          const scored = round.hits.filter(({from: a, to, amount}) => amount > 0 && Math.floor((a - 1) / UNITS) === seat - 1 && round.popped.includes(to)).length;
          mood = own(round.popped) >= 2 ? "worry" : scored >= 1 ? "cheer" : "calm";
        } else if (round && left && since < MOVE + 300) mood = "shout";
        else if (event?.action === "pick" && event.seat === seat) mood = "cheer";
        if (seat === chosen || turn) {
          c.fillStyle = seat === chosen ? "rgba(255,226,94,.28)" : "rgba(255,255,255,.14)"; c.strokeStyle = seat === chosen ? "#ffe25e" : "rgba(255,255,255,.5)"; c.lineWidth = 2;
          c.beginPath(); c.roundRect(at.x - at.w / 2 + 4, at.y - at.h / 2 + 3, at.w - 8, at.h - 6, 12); c.fill(); c.stroke();
        }
        const lift = at.h * (small ? .14 : .13);
        c.save(); c.translate(at.x, at.y - lift); c.scale(at.size, at.size); c.globalAlpha = left || !units ? 1 : .45;
        captain(c, team, still ? mood === "shout" ? "calm" : mood : mood, time + seat * .37, seat === chosen);
        c.restore();
        const size = small ? 15 : Math.max(12, at.h * .125);
        const foot = at.y + at.h * (small ? .41 : .47) - (small ? 0 : size * .4);
        this.text(small ? (names[seat - 1] ?? "").replace(/隊?( \d+) 號$/, "$1") : names[seat - 1] ?? "", at.x, foot - size * 1.1, size, {fit: at.w - 6, least: small ? 12 : size});
        this.text(units ? left ? `剩 ${left} 隻` : "都變泡泡了" : squads[seat].map((kind) => KINDS[kind].name).join("＋") || "還沒選", at.x, foot, size * .88, {color: TEAMS[team].soft, weight: 500, fit: at.w - 6, least: 10});
        if (mood === "shout" && !still && (seat * 7 + (round?.number ?? 0) * 3) % 10 < 3) this.bubbleText(["衝啊！", "搶旗子！", "跟我來！"][(seat + round.number) % 3], at.x + (small ? 0 : (team === 1 ? .85 : -.85) * at.size), at.y - lift - at.size * (small ? .66 : .5), small ? 12 : size);
      }
    }

    bubbleText(words, x, y, size) {
      const {c} = this;
      c.font = `700 ${size}px ${FONT}`;
      const w = c.measureText(words).width + size * 1.2;
      x = Math.max(w / 2 + 3, Math.min(this.width - w / 2 - 3, x));
      c.fillStyle = "#fff"; c.beginPath(); c.roundRect(x - w / 2, y - size * .8, w, size * 1.6, size * .7); c.fill();
      this.text(words, x, y + size * .05, size, {color: "#3a2478"});
    }

    host(place, words, time, small) {
      const {c} = this, size = small ? 14 : Math.max(16, this.height * .032), foot = place.y + place.cell * TALL + (small ? 36 : -size * .5);
      c.font = `700 ${size}px ${FONT}`;
      const w = c.measureText(words).width + size * 3.9, h = size * 2.2, x = small ? this.width / 2 - w / 2 : place.x + size * .5;
      c.fillStyle = "#fff"; c.strokeStyle = "#5b34a8"; c.lineWidth = 3;
      c.beginPath(); c.roundRect(x, foot - h, w, h, h / 2); c.fill(); c.stroke();
      c.save(); c.translate(x + size * 1.35, foot - h * .56); c.scale(size * 2.7, size * 2.7); octopus(c, time); c.restore();
      this.text(words, x + size * 2.9, foot - h * .47, size, {align: "left", color: "#3a2478"});
    }

    confetti(team, time) {
      const {c} = this, colors = team ? [TEAMS[team].main, TEAMS[team].soft, "#ffd45e"] : [TEAMS[1].main, TEAMS[2].main, "#ffd45e"];
      for (let i = 0; i < 70; i++) {
        const x = (i * 137.5 + Math.sin(time + i) * 20) % this.width, y = (time * (50 + i % 7 * 14) + i * 61) % (this.height + 20) - 10;
        c.fillStyle = colors[i % 3]; c.save(); c.translate(x, y); c.rotate(time * 2 + i); c.fillRect(-4, -2.5, 8, 5); c.restore();
      }
    }

    /** The captain at a point of the canvas, 0 for none. */
    seatAt(x, y) {
      return this.spots.find((spot) => Math.abs(x - spot.x) <= spot.w / 2 && Math.abs(y - spot.y) <= spot.h / 2)?.seat ?? 0;
    }
  };
})();
