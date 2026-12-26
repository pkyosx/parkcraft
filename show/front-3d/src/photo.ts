// A picture of the world as it is seen now, made and kept on the device of the visitor. The button, the card on phones and the layout of the picture are all in this file.
import {cover} from './back';

export type Shot = {/** The island that is looked at, or the park. */ place: string; /** Time in the park. */ when: string; file: string};

const STYLE = `
#photo-card{position:fixed;inset:0;z-index:8;display:grid;grid-template-rows:minmax(0,1fr) auto auto;justify-items:center;align-content:center;gap:12px;box-sizing:border-box;padding:max(16px,env(safe-area-inset-top)) 16px max(16px,env(safe-area-inset-bottom));background:#231b3ee6;color:#fff4dc}
#photo-card img{align-self:end;max-width:100%;max-height:100%;border-radius:14px;-webkit-touch-callout:default;-webkit-user-select:auto;user-select:auto}#photo-card p{margin:0;font-size:14px}#photo-card div{display:flex;gap:8px}
#photo-card button{width:auto;height:46px;padding:0 20px;background:#ffffff24;font:inherit}#photo-card .main{background:#ffc862;color:#231b3e;font-weight:600}`;
const FONT = 'system-ui,"PingFang TC","Noto Sans TC",sans-serif';
const layout = (c: CanvasRenderingContext2D, w: number, h: number, s: Shot) => {
  const u = Math.max(9, Math.min(w, h) / 48), name = `700 ${u * 1.9}px ${FONT}`, small = `500 ${u * 1.15}px ${FONT}`, words = `${s.when}・八爪樂園 ParkCraft`;
  c.font = name; let long = c.measureText(s.place).width; c.font = small; long = Math.max(long, c.measureText(words).width); const x = u * 1.4, high = u * 5.2, y = h - u * 1.4 - high;
  c.fillStyle = '#231b3ed9'; c.beginPath(); c.roundRect(x, y, long + u * 2.8, high, u * 1.1); c.fill(); c.textBaseline = 'middle'; c.fillStyle = '#ffc862'; c.font = name; c.fillText(s.place, x + u * 1.4, y + u * 1.85); c.fillStyle = '#fff4dc'; c.font = small; c.fillText(words, x + u * 1.4, y + u * 3.8);
};
const button = (words: string, act: () => void, name = '') => { const e = document.createElement('button'); e.type = 'button'; e.textContent = words; e.className = name; e.addEventListener('click', act); return e; };

/** shoot draws the world and tells what is in it; its canvas can only be read until the page is shown again. */
export const createPhoto = (canvas: HTMLCanvasElement, shoot: () => Shot | null, say: (words: string) => void) => {
  const style = document.createElement('style'); style.textContent = STYLE; document.head.append(style);
  const failed = () => say('這次沒拍成，再按一次看看'), save = (url: string, file: string) => { const a = document.createElement('a'); a.href = url; a.download = file; a.click(); };
  const card = (blob: Blob, url: string, name: string) => {
    const box = document.createElement('section'), img = document.createElement('img'), row = document.createElement('div'), hint = document.createElement('p'), file = new File([blob], name, {type: blob.type}), close = () => { uncover(); box.remove(); URL.revokeObjectURL(url); opener.focus(); }, main = button('存圖', () => save(url, name), 'main');
    box.id = 'photo-card'; box.setAttribute('role', 'dialog'); box.setAttribute('aria-label', '拍好的照片'); img.src = url; img.alt = '剛剛拍的照片'; hint.textContent = '也可以長按照片來存'; row.append(main); if (navigator.canShare?.({files: [file]})) row.append(button('分享', () => { navigator.share({files: [file]}).catch(() => {}); })); row.append(button('關閉', close));
    box.append(img, hint, row); box.addEventListener('keydown', (e) => { if (e.key === 'Escape') close(); }); const uncover = cover(close); document.body.append(box); main.focus();
  };
  const take = () => {
    const shot = shoot(), copy = document.createElement('canvas'), c = copy.getContext('2d'); if (!shot || !c) return failed();
    copy.width = canvas.width; copy.height = canvas.height; c.drawImage(canvas, 0, 0); layout(c, copy.width, copy.height, shot);
    copy.toBlob((blob) => { if (!blob) return failed(); const url = URL.createObjectURL(blob); if (matchMedia('(pointer: coarse)').matches) return card(blob, url, shot.file); save(url, shot.file); setTimeout(() => URL.revokeObjectURL(url), 60000); say('照片存好了，在下載資料夾'); }, 'image/jpeg', 0.92);
  };
  const opener = button('📷', () => take()); opener.id = 'photo'; opener.title = '拍照'; opener.setAttribute('aria-label', '把眼前的畫面拍成照片'); document.querySelector('nav')!.prepend(opener);
};
