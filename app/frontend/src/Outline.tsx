import { useEffect, useRef, useState, type RefObject } from "react";

interface Entry {
  text: string;
  level: 2 | 3;
  el: HTMLElement;
}

interface Props {
  /** Scrolling element that contains the rendered document. */
  scroller: RefObject<HTMLElement | null>;
  /** Changes whenever the rendered document changes. */
  version: unknown;
}

// A heading counts as the current section once it reaches this far from the top.
const ACTIVE_OFFSET = 96;

/** Table of contents of the open document (## and ###). */
export function Outline({ scroller, version }: Props) {
  const [entries, setEntries] = useState<Entry[]>([]);
  const [active, setActive] = useState(0);
  // The section chosen in the index. Near the end of a short document the
  // pane cannot bring it to the top, so it stays marked while it is visible.
  const chosen = useRef<number | null>(null);

  useEffect(() => {
    const root = scroller.current;
    if (!root) return;
    const read = () => {
      const found = Array.from(root.querySelectorAll<HTMLElement>(".markdown h2, .markdown h3")).map((el) => ({
        el,
        text: el.textContent?.trim() ?? "",
        level: (el.tagName === "H2" ? 2 : 3) as 2 | 3,
      }));
      setEntries(found.filter((e) => e.text));
    };
    read();
    // Headings appear after the document renders; keep the list current.
    const mo = new MutationObserver(read);
    mo.observe(root, { childList: true, subtree: true });
    return () => mo.disconnect();
  }, [scroller, version]);

  useEffect(() => {
    chosen.current = null;
    setActive(0);
  }, [version]);

  useEffect(() => {
    const root = scroller.current;
    if (!root || entries.length === 0) return;
    const onScroll = () => {
      const pane = root.getBoundingClientRect();
      const top = pane.top;
      const pick = chosen.current;
      if (pick !== null && entries[pick]) {
        const at = entries[pick].el.getBoundingClientRect().top;
        if (at >= top && at < pane.bottom) return setActive(pick);
        chosen.current = null;
      }
      let idx = 0;
      entries.forEach((e, i) => {
        if (e.el.getBoundingClientRect().top - top <= ACTIVE_OFFSET) idx = i;
      });
      setActive(idx);
    };
    root.addEventListener("scroll", onScroll, { passive: true });
    return () => root.removeEventListener("scroll", onScroll);
  }, [scroller, entries]);

  if (entries.length < 2) return null;

  return (
    <nav className="outline" aria-label="En este documento">
      <p className="outline-title">En este documento</p>
      <ul>
        {entries.map((e, i) => (
          <li key={i} className={e.level === 3 ? "outline-sub" : undefined}>
            <button
              type="button"
              aria-current={i === active ? "location" : undefined}
              onClick={() => {
                chosen.current = i;
                setActive(i);
                e.el.setAttribute("tabindex", "-1");
                e.el.scrollIntoView?.({ block: "start" });
                e.el.focus({ preventScroll: true });
              }}
            >
              {e.text}
            </button>
          </li>
        ))}
      </ul>
    </nav>
  );
}
