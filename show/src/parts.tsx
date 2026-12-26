import React, {useContext, useRef} from "react";
import {Rising} from "./audience";
import {Bursts} from "./room";
import {Avatar, Octopus, Sweat} from "./kit/characters";
import type {Mood} from "./kit/characters";
import {Star} from "./kit/scenes";
import {T} from "./kit/util";
import type {Player} from "./feed";
import type {Look} from "./look";
import {Portrait} from "./face";

export type Pose = {mood: Mood; arm: number; armL: number; hop: number; sweat: boolean; /** Question marks around the head. */ puzzled?: boolean};
export const STILL = {arm: 15, armL: 0, hop: 0, sweat: false};
const STANDING = {arm: 15, armL: 0, hop: 0};
export const waving = (time: number, seat: number): Pose => ({...STILL, mood: "happy", arm: time ? 135 + 15 * Math.sin(time * 7 + seat) : 140});
export const cheering = (time: number): Pose => ({...STILL, mood: "happy", arm: 150, armL: 150, hop: time ? 34 * Math.abs(Math.sin(time * 5)) : 0});

export function modelName({model = "", effort = ""}: Pick<Player, "model" | "effort">) {
  const capital = (word: string) => word.charAt(0).toUpperCase() + word.slice(1);
  const name = model.replace(/^claude-([a-z]+)-(\d+)-(\d+)$/, (_, family, major, minor) => `${capital(family)} ${major}.${minor}`).replace(/^gpt-([\d.]+)-([a-z]+)$/, (_, version, family) => `GPT-${version} ${capital(family)}`);
  return name && effort ? `${name} ${capital(effort)}` : name;
}

export function Robot({look, pose, seat, time, scale = 1, flip = false, x = 0, y = 0}: {look: Look; pose: Pose; seat: number; time: number; scale?: number; flip?: boolean; x?: number; y?: number}) {
  const {seats, small} = useContext(Bursts);
  const bursts = seats[seat - 1] ?? [];
  // Waving back says nothing about how the match is going.
  const cheered = bursts.length > 0;
  const {sweat, puzzled, ...given} = pose;
  const rest = cheered ? {...given, armL: Math.max(given.armL, time ? 135 + 15 * Math.sin(time * 9) : 140)} : given;
  const {badge, ...colors} = look;
  return (
    <g transform={`translate(${x} ${y})`}><g className={`bot bot-${seat}`}>
      <Avatar scale={scale} flip={flip} look={flip ? -1 : 1} time={time} seed={seat * 3} {...colors} {...rest} />
      {badge && <g transform={`translate(0 ${-rest.hop}) scale(${scale})`}><Star y={-74} r={17} fill="#fff4dc" /></g>}
      {sweat && <g transform={`scale(${scale})`}><Sweat x={flip ? 74 : -98} y={-215} time={time + seat * 0.3} /></g>}
      {puzzled && <g transform={`scale(${scale})`}>{[[-112, -196, 58], [104, -226, 76]].map(([across, up, size], at) => <T key={at} x={across} y={up + (time ? 7 * Math.sin(time * 5 + at * 2) : 0)} size={size} fill="#ffc862" stroke="#3a1a30" sw={12}>？</T>)}</g>}
      {cheered && <g transform={`scale(${scale})`}><Rising bursts={bursts} still={!time} small={small} /></g>}
    </g></g>
  );
}

/** A still portrait, next to a name or a score. */
export const RobotFace = ({look: {badge, ...colors}, seat}: {look: Look; seat: number}) => (
  <svg className="robot-face" style={{background: colors.color}} viewBox="-72 -226 144 144" aria-hidden="true"><Avatar look={1} time={0} seed={seat * 3} mood="ok" {...colors} {...STANDING} />{badge && <Star x={46} y={-108} r={24} fill="#fff4dc" />}</svg>
);

export function Plate({player, className, label, children}: {player: Player; className: string; label: string; children: React.ReactNode}) {
  const about = player.house ? ["樂園選手"] : [modelName(player), player.author?.name !== player.name && player.author?.name].filter(Boolean) as string[];
  return (
    <div className={`plate ${className}`}>
      {player.author?.look && <Portrait look={player.author.look} size={40} />}
      <div className="who"><strong>{player.name}</strong>{about.map((text) => <span key={text}>{text}</span>)}</div>
      <div className="count" role="img" aria-label={label}>{children}</div>
    </div>
  );
}

/** Lines are written with a space around names, which may be in any script. Between two Chinese characters it goes. */
export const tidy = (line: string) => line.replace(/(\p{Script=Han}) (?=\p{Script=Han})/gu, "$1");

/** A line with two exclamation marks in a row is shouted. */
export function Host({line, look, excited, time}: {line: string; look: [number, number]; excited: boolean; time: number}) {
  const said = useRef(line);
  if (line) said.current = line;
  const shouts = said.current.includes("！！");
  return (
    <div className="host">
      <svg viewBox="-34 -78 68 84" role="img" aria-label="主持人小章魚"><Octopus look={look} hop={time && excited ? (shouts ? 16 : 10) * Math.abs(Math.sin(time * (shouts ? 9 : 6))) : 0} time={time} /></svg>
      <p className={["bubble", !line && "quiet", shouts && "shout"].filter(Boolean).join(" ")} aria-live="polite">{tidy(said.current)}</p>
    </div>
  );
}
