import React, {useState} from "react";

/** Small enough to show the whole board, and without what leads home or is told above the map: that is right behind, and closing the window goes there. */
const SMALL = '@media (max-width: 480px) { html { zoom: .82; } } .masthead .brand, .masthead a[href="/"], .page > header, .announcement { display: none; } .replay .small .board { width: 100% !important; }';

/** Another page of the park over the map, which goes on below. `onHome` gets the links that lead back to the map, `children` are shown instead of a page. */
export function SmallWindow({title, address, what = "比賽", children, onClose, onHome = onClose}: {title: string; address: string | null; /** What is on the page, to say what is being waited for. */ what?: string; children?: React.ReactNode; onClose: () => void; onHome?: (to: URL) => void}) {
  const [large, setLarge] = useState(innerWidth <= 600);
  const [loading, setLoading] = useState(true);
  const arrived = (event: React.SyntheticEvent<HTMLIFrameElement>) => {
    setLoading(false);
    const page = event.currentTarget.contentDocument;
    if (!page) return;
    page.defaultView!.addEventListener("pagehide", () => setLoading(true));
    const style = page.createElement("style");
    style.textContent = SMALL;
    page.head.append(style);
    page.addEventListener("click", (click) => {
      const link = (click.target as Element).closest?.("a");
      if (!link || click.metaKey || click.ctrlKey || click.shiftKey) return;
      const to = new URL(link.href);
      if (to.origin !== location.origin || to.pathname !== "/" && !to.pathname.startsWith("/island/")) return;
      click.preventDefault();
      click.stopPropagation();
      onHome(to);
    }, true);
    page.addEventListener("keydown", (key) => { if (key.key === "Escape" && !key.defaultPrevented) onClose(); });
  };
  return (
    <section className={`match${large ? " large" : ""}`} aria-label={title} onKeyDown={(event) => { event.stopPropagation(); if (event.key === "Escape") onClose(); }}>
      <div><h2>{title}</h2><button type="button" onClick={() => setLarge(!large)}>{large ? "縮小" : "放大"}</button><button type="button" autoFocus onClick={onClose}>關閉</button></div>
      {address ? <iframe title={title} src={address} onLoad={arrived} /> : children}
      {address && loading && <p className="loading" role="status">正在載入{what}。</p>}
    </section>
  );
}
