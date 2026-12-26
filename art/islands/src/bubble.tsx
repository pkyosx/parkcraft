import React from 'react';
import {C, RADIUS} from './tokens';
import {T, clamp01, easeOutBack, textWidth} from './util';

/** 依寬度折行（單位與字級相同）。保留換行字元；英文不拆字，標點不放行首；超過行數以「…」結尾 */
export const wrapText = (text: string, width: number, size: number, maxLines = 4): string[] => {
  const max = width / size, out: string[] = [];
  for (const para of text.trim().split(/\r?\n/)) {
    let line = '';
    for (const word of para.match(/[!-~]+|\s+|[^\s!-~]/gu) ?? []) {
      // 比整行還長的英數（例如網址）逐字拆開
      for (const part of textWidth(word) > max ? [...word] : [word]) {
        if (textWidth(line + part) <= max || !line) { line += part; continue; }
        if (/^[，。、！？；：」』）…]/.test(part)) { const c = [...line], tail = c.pop()!; if (c.length) { out.push(c.join('').trimEnd()); line = tail + part; continue; } }
        out.push(line.trimEnd()); line = part.trimStart();
      }
    }
    out.push(line.trimEnd());
  }
  if (out.length <= maxLines) return out;
  const cut = out.slice(0, maxLines), c = [...cut[maxLines - 1]];
  while (c.length && textWidth(c.join('') + '…') > max) c.pop();
  cut[maxLines - 1] = c.join('') + '…';
  return cut;
};

export type SpeechBubbleProps = {
  /** 尾巴尖端的位置（通常放在角色頭上） */ x?: number; y?: number; scale?: number; /** 要說的話，可用 \n 換行 */ text: string;
  /** 文字區的最大寬度；字少時泡泡會自動縮窄 */ width?: number; size?: number; maxLines?: number;
  /** 泡泡在尾巴的哪個方向：left 往左伸、center 置中、right 往右伸 */ align?: 'left' | 'center' | 'right';
  /** 彈出進度 0~1，1 是完全打開 */ open?: number; bg?: string; fg?: string; border?: string;
};
/** 對話泡泡：外框依文字自動調整大小，往上長高 */
export const SpeechBubble: React.FC<SpeechBubbleProps> = ({x = 0, y = 0, scale = 1, text, width = 340, size = 30, maxLines = 4, align = 'center', open = 1, bg = '#fffaf0', fg = C.ink, border = C.plum}) => {
  const p = clamp01(open);
  if (p <= 0.001 || !text.trim()) return null;
  const lines = wrapText(text, width, size, maxLines), lh = size * 1.4, w = Math.max(size * 3, ...lines.map((l) => textWidth(l) * size)) + size * 1.8, h = lines.length * lh + size * 1.1, r = Math.min(RADIUS.bubble, h / 2), tail = 26;
  const inset = r + 20, left = align === 'center' ? -w / 2 : align === 'left' ? -w + inset : -inset, b = -tail, top = b - h, R = left + w;
  const d = `M${left + r} ${top}H${R - r}A${r} ${r} 0 0 1 ${R} ${top + r}V${b - r}A${r} ${r} 0 0 1 ${R - r} ${b}H16L0 0L-12 ${b}H${left + r}A${r} ${r} 0 0 1 ${left} ${b - r}V${top + r}A${r} ${r} 0 0 1 ${left + r} ${top}Z`;
  return <g transform={`translate(${x} ${y}) scale(${scale * easeOutBack(p)})`}><path d={d} transform="translate(5 9)" fill={C.night} opacity={0.25} /><path d={d} fill={bg} stroke={border} strokeWidth={5} strokeLinejoin="round" />{lines.map((l, i) => <T key={i} x={left + w / 2} y={top + size * 0.55 + lh * (i + 0.5) + size * 0.36} size={size} fill={fg}>{l}</T>)}</g>;
};
