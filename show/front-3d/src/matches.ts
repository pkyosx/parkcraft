// The matches to come and those that ended last, listed in the small window as on the 2D map. Names come from others and only go into textContent.
import type {createWindow} from './window';

type Player = {name: string; score?: number; winner?: boolean};
type Match = {match?: string; table?: number; starts_at?: string; ended_at?: string; game: {kind: string; title: string}; players: Player[]};
type Live = {now: string; delay_ms: number; schedule?: Match[] | null; recent?: Match[] | null};
/** As in tally.ts of the 2D page, which must stay the same. */
const TALLY: Record<string, (score: number) => string> = {reversi: (n) => `${n} 顆`, armies: (n) => `${n} 分`, hearts: (n) => `${n} 分`, football: (n) => `${n} 球`, ninetynine: (n) => `撐過 ${n} 人`};
const TEAMS: Record<string, string[]> = {armies: ['珊瑚隊', '海浪隊']}, TIE: Record<string, string> = {hearts: '同分時，收下較多墩的人勝'};
/** Most matches are planned only half a minute ahead, so an open list has to keep up. */
const AGAIN = 10000;
const put = (tag: string, words: string, name = '') => { const e = document.createElement(tag); e.textContent = words; e.className = name; return e; };
const clock = (time: string) => new Date(time).toLocaleTimeString('zh-TW', {hour: '2-digit', minute: '2-digit', hour12: false});
const sides = ({game, players}: Match): Player[] => { const teams = TEAMS[game.kind]; return teams ? teams.map((name, i) => ({...players[i * players.length / teams.length], name})) : players; };
const outcome = ({name, score, winner}: Player, kind: string) => [winner ? '勝' : '', name, score === undefined ? '' : TALLY[kind]?.(score) ?? String(score)].filter(Boolean).join(' ');

export const createMatches = (small: ReturnType<typeof createWindow>) => {
  const ask = async (): Promise<Live> => { const r = await fetch('/api/live', {cache: 'no-store', signal: AbortSignal.timeout(12000)}); if (!r.ok) throw new Error(String(r.status)); return r.json(); };
  const head = (m: Match, more: string) => { const e = put('h3', m.game.title); e.append(put('small', more)); return e; };
  const coming = (live: Live) => (live.schedule ?? []).filter((m) => Date.parse(m.starts_at!) > Date.parse(live.now)).sort((a, b) => Date.parse(a.starts_at!) - Date.parse(b.starts_at!)).map((m) => {
    const e = put('li', ''); e.append(head(m, `${clock(m.starts_at!)} 開打 · 第 ${m.table} 桌`), put('div', m.players.map((p) => p.name).join(m.players.length > 2 ? '、' : ' 對 '))); return e;
  });
  /** A result stays out of sight until everybody has watched the last move. */
  const ended = (live: Live) => (live.recent ?? []).filter((m) => Date.parse(m.ended_at!) <= Date.parse(live.now) - live.delay_ms).map((m) => {
    const e = put('li', ''), said = put('div', '', 'sides'), id = encodeURIComponent(m.match!), won = m.players.find((p) => p.winner); said.append(...sides(m).map((p) => put('span', outcome(p, m.game.kind), p.winner ? 'won' : '')));
    if (TIE[m.game.kind] && won && m.players.some((p) => !p.winner && p.score === won.score)) said.append(put('small', `（${TIE[m.game.kind]}）`));
    const go = (words: string, title: string, address: string) => { const b = put('button', words); b.addEventListener('click', () => small.open({title: `${m.game.title}　${title}`, address, what: title})); return b; };
    e.append(head(m, `${clock(m.ended_at!)} 結束`), said, go('精彩回顧', '精彩回顧', `/recap?match=${id}`), go('看回放與下載', '回放', `/watch?match=${id}`)); return e;
  });
  const list = (title: string, what: string, none: string, rows: (live: Live) => HTMLElement[], again: number) => {
    const page = small.list(title, `正在讀取${what}。`); let timer = 0;
    const read = async () => {
      if (!page.open()) return clearInterval(timer); if (document.hidden) return;
      try { const all = rows(await ask()); if (page.open()) page.put(all, none); } catch { if (page.open()) page.put([], again ? '暫時讀不到，會自動再試。' : '暫時讀不到，請關掉再打開一次。'); }
    };
    if (again) timer = window.setInterval(read, again); void read();
  };
  return {
    schedule: () => list('場次表', '場次表', '現在沒有排好的比賽。旅客約好下一場，就會出現在這裡。', coming, AGAIN),
    recent: () => list('剛打完', '剛打完的比賽', '還沒有打完的比賽。', ended, 0),
  };
};
