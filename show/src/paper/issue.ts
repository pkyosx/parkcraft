export type Piece = {text: string} | {quote: number};
export type Quote = {n: number; speaker_name: string; text: string; island: string};
export type Story = {
  id: string; title: string; screen_title: string; news_point: string; reporter_name: string; islands: string[]; matches: string[];
  video: {url: string; poster: string} | null; body: Piece[][]; quotes: Quote[];
};
export type Other = {title: string; reporter_name: string; islands: string[]; why_not: string};
export type Published = {
  issue: number; date: string; status: "published"; published_at: string; corrected_at?: string;
  lead: Story; editor: {name: string; comment: string}; /** Missing when there are none. */ others?: Other[];
};
export type Withdrawn = {issue: number; date: string; status: "withdrawn"};
export type Issue = Published | Withdrawn;
export type Row = {issue: number; date: string; title: string; id: string};
/** Only issues that are published now, the newest first. begun stays true when all of them are withdrawn. */
export type Front = {latest: Published | null; issues: Row[]; begun: boolean};

export const nothingYet = ({begun}: Pick<Front, "begun">) => begun ? "今天沒有新聞" : "第一期還在編，出刊後就看得到。";

/** Marks inside a quote become the inner ones, as in the text that the editors agree to on the server. */
const quoted = (text: string) => `「${text.replaceAll("「", "『").replaceAll("」", "』")}」`;

export const paragraphs = ({body, quotes}: Pick<Story, "body" | "quotes">) => body.map((pieces) => pieces.map((piece) => {
  if ("text" in piece) return piece.text;
  const quote = quotes.find(({n}) => n === piece.quote);
  return quote ? quoted(quote.text) : "";
}).join(""));

export const placesOf = (islands: string[], names: Record<string, string>) => islands.flatMap((id) => names[id] ?? []).join("、");

/** The date is a day in Taiwan already, so no clock may move it. */
export const dayOf = (date: string) => { const [year, month, day] = date.split("-").map(Number); return `${year} 年 ${month} 月 ${day} 日`; };

export const replaysOf = (matches: string[]) => matches.map((match, n) => ({address: `/watch?match=${encodeURIComponent(match)}`, label: matches.length > 1 ? `看第 ${n + 1} 場的回放` : "看回放"}));

/** ?issue=<number>; without one it is the latest. */
export function issueIn(search: string): number | null {
  const wanted = new URLSearchParams(search).get("issue") ?? "";
  return /^[1-9]\d{0,8}$/.test(wanted) ? Number(wanted) : null;
}

export const addressOf = (issue: number) => `/paper?issue=${issue}`;
