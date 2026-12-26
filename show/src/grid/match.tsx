import React from "react";
import {SmallWindow} from "../window";

export type Match = {game: string; island: string; name: string; table: number};

export function MatchWindow({match, onClose}: {match: Match; onClose: () => void}) {
  const demo = "demo" in window;
  return <SmallWindow title={`${match.island}　${match.name}`} address={demo ? null : `/${match.game}?table=${match.table}&here`} onClose={onClose}><p>這是示範檔，沒有連到伺服器。正式的頁面會在這裡播這一桌的比賽。</p></SmallWindow>;
}
