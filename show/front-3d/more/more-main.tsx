import React from "react";
import {createRoot} from "react-dom/client";
import css from "./more.css";
import {MoreAbout} from "./more";

/** For pages that are not made with React: showMore(box, id) fills a box for a resident, and what it answers empties the box again. */
Object.assign(window, {
  showMore(box: HTMLElement, id: string) {
    if (!document.getElementById("more-style")) document.head.append(Object.assign(document.createElement("style"), {id: "more-style", textContent: css}));
    const root = createRoot(box);
    root.render(<MoreAbout id={id} />);
    return () => root.unmount();
  },
});
