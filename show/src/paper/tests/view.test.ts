import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {describe, it} from "node:test";
import {createElement} from "react";
import {renderToStaticMarkup} from "react-dom/server";
import {readsPages} from "../../tests/tsx.mjs";
import type {Issue, Published} from "../issue.ts";

readsPages();
const {List, Shown} = await import("../view.tsx");
const read = (path: string) => readFileSync(new URL(path, import.meta.url), "utf8");
const [second, first]: Published[] = JSON.parse(read("../../../sim/paper.json"));
const names = {ninetynine: "九九島", lighthouse: "燈塔島"};
const html = (issue: Issue) => renderToStaticMarkup(createElement(Shown, {issue, names}));
const words = (page: string) => page.replace(/<[^>]*>/g, "\n").split("\n").filter(Boolean);

describe("Shown", () => {
  it("has the whole issue in the order of reading", () => {
    const text = words(html(first)), order = ["第 1 期　", "2026 年 12 月 24 日", "積木塔撐到最後", "海獺的積木塔晃了一整晚，最後一塊還是放上去了", "記者甲", "九九島", "測試的報導從這裡開始。海獺想在九九島疊一座塔。", "看回放", "主編乙的評語", first.editor.comment, "這一期的其他故事", "誰把雪人的帽子戴走了", "記者丙", `沒有選上的原因：${first.others![0].why_not}`];
    const at = order.map((line) => text.indexOf(line));
    assert.ok(at.every((place, n) => place > (at[n - 1] ?? -1)), at.join());
  });
  it("folds each of the other stories", () => assert.equal(html(first).split("<details><summary>").length - 1, 2));
  it("ends with the comment when there are no other stories, and has no link without a match", () => {
    assert.equal(words(html(second)).at(-1), second.editor.comment);
    assert.equal(html(second).includes("<a "), false);
  });
  it("shows the cover of a video between the byline and the text, and loads no video", () => {
    const page = html({...second, lead: {...second.lead, video: {url: "/api/paper/2/video", poster: "/api/paper/2/poster"}}});
    assert.ok(page.indexOf("記者丁") < page.indexOf('src="/api/paper/2/poster"') && page.indexOf('src="/api/paper/2/poster"') < page.indexOf("測試的第二篇"));
    assert.equal(page.includes("/api/paper/2/video"), false);
  });
  it("goes straight from the byline to the text without a video", () => assert.match(html(second), /燈塔島<\/span><\/p><div class="body">/));
  it("says in Taiwan's time when it was corrected", () => assert.ok(words(html({...first, corrected_at: "2026-12-24T17:05:00Z"})).join("").includes("12/25 01:05 更正過")));
  it("says only that a withdrawn issue is gone", () => assert.deepEqual(words(html({issue: 2, date: "2026-12-24", status: "withdrawn"})), ["這一期已下架"]));
  it("keeps markup and addresses in the texts as text", () => {
    const text = "<script>x()</script> https://example.com", page = html({...second, lead: {...second.lead, title: text, news_point: text, reporter_name: text, body: [[{text}, {quote: 1}]], quotes: [{n: 1, speaker_name: text, text, island: "gate"}]}, editor: {name: text, comment: text}, others: [{title: text, reporter_name: text, islands: [], why_not: text}]});
    assert.equal(page.split("&lt;script&gt;x()&lt;/script&gt; https://example.com").length - 1, 10);
    assert.doesNotMatch(page, /<script|<a /);
  });
});

describe("List", () => {
  it("links every issue by title and date to its own address", () => {
    const page = renderToStaticMarkup(createElement(List, {rows: [{issue: 1, date: first.date, title: first.lead.title, id: first.lead.id}], onOpen() {}}));
    assert.match(page, /<a href="\/paper\?issue=1"><span>積木塔撐到最後<\/span><time dateTime="2026-12-24">2026 年 12 月 24 日<\/time><\/a>/i);
  });
});

describe("paper.html", () => {
  it("ends with the sentence about the staff, whatever the program shows", () => assert.match(read("../../../../web/paper.html"), /<div id="paper"><\/div>\n  <p class="ending">島上的員工有時會演出小故事<\/p>\n<\/main>/));
});
