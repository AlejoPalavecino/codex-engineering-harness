import { useEffect, useRef, useState, type KeyboardEvent } from "react";
import { createPortal } from "react-dom";
import { Icon } from "./Icon";
import { useModal } from "./useModal";

export interface Size {
  width: number;
  height: number;
}

export type DiagramContent = { svg: string } | { image: string };

const steps = [0.25, 0.5, 0.75, 1, 1.25, 1.5, 2, 3, 4];

/** The next zoom step above or below, from any value (fitting lands between steps). */
export function nextZoom(zoom: number, delta: 1 | -1): number {
  const eps = 0.001;
  return delta > 0 ? (steps.find((s) => s > zoom + eps) ?? Math.max(zoom, steps[steps.length - 1])) : ([...steps].reverse().find((s) => s < zoom - eps) ?? Math.min(zoom, steps[0]));
}

/** The zoom that shows the whole diagram, without blowing small ones up past 200 %. */
export function fitZoom(content: Size, space: Size): number {
  if (content.width <= 0 || content.height <= 0 || space.width <= 0 || space.height <= 0) return 1;
  return Math.min(space.width / content.width, space.height / content.height, 2);
}

/** Size from the SVG's viewBox: Mermaid's own width is "100%". */
export function svgSize(svg: SVGSVGElement | null): Size | null {
  const box = svg?.getAttribute("viewBox")?.trim().split(/[\s,]+/).map(Number);
  return box?.length === 4 && box.every(Number.isFinite) && box[2] > 0 && box[3] > 0 ? { width: box[2], height: box[3] } : null;
}

/** A diagram over the whole window. */
export function DiagramViewer({ title, content, onClose }: { title: string; content: DiagramContent; onClose(): void }) {
  const dialog = useModal();
  const canvas = useRef<HTMLDivElement>(null);
  const [size, setSize] = useState<Size | null>(null);
  const [space, setSpace] = useState<Size>({ width: 0, height: 0 });
  const [manual, setManual] = useState<number | null>(null);
  const zoom = manual ?? (size ? fitZoom(size, space) : 1);
  const percent = `${Math.round(zoom * 100)}%`;

  useEffect(() => {
    const el = canvas.current;
    if (!el) return;
    const measure = () => {
      const style = getComputedStyle(el);
      setSpace({
        width: el.offsetWidth - parseFloat(style.paddingLeft || "0") * 2 - 2,
        height: el.offsetHeight - parseFloat(style.paddingTop || "0") * 2 - 2,
      });
    };
    measure();
    if ("svg" in content) setSize(svgSize(el.querySelector("svg")));
    window.addEventListener("resize", measure);
    return () => window.removeEventListener("resize", measure);
  }, [content]);

  function onKeyDown(e: KeyboardEvent) {
    if (e.key === "Escape") onClose();
    else if (e.ctrlKey || e.metaKey || e.altKey) return;
    else if (e.key === "+" || e.key === "=") setManual(nextZoom(zoom, 1));
    else if (e.key === "-") setManual(nextZoom(zoom, -1));
    else if (e.key === "0") setManual(null);
    else return;
    e.preventDefault();
    e.stopPropagation();
  }

  return (
    <dialog
      ref={dialog}
      className="diagram-viewer"
      aria-label={title}
      onKeyDown={onKeyDown}
      onCancel={(e) => {
        e.preventDefault();
        onClose();
      }}
    >
      <header>
        <h2>{title}</h2>
        <div role="group" aria-label="Zoom" className="arch-zoom">
          <button type="button" aria-label="Alejar" onClick={() => setManual(nextZoom(zoom, -1))}>
            −
          </button>
          <span role="status" aria-label="Zoom actual" className="arch-zoom-value">
            {percent}
          </span>
          <button type="button" aria-label="Acercar" onClick={() => setManual(nextZoom(zoom, 1))}>
            +
          </button>
          <button type="button" aria-pressed={manual === null} onClick={() => setManual(null)}>
            Ajustar
          </button>
        </div>
        <button type="button" data-autofocus onClick={onClose}>
          Cerrar
        </button>
      </header>
      {/* Focusable so the arrows scroll it. */}
      <div ref={canvas} className="diagram-canvas" tabIndex={0} role="region" aria-label="Diagrama">
        <div className="diagram-sheet" style={size ? { width: size.width * zoom, height: size.height * zoom } : undefined}>
          {"svg" in content ? (
            // Same markup the page already shows: Mermaid sanitized it in strict mode.
            <div className="diagram-svg" dangerouslySetInnerHTML={{ __html: content.svg }} />
          ) : (
            <img src={content.image} alt={title} onLoad={(e) => setSize({ width: e.currentTarget.naturalWidth || 1, height: e.currentTarget.naturalHeight || 1 })} />
          )}
        </div>
      </div>
    </dialog>
  );
}

/** «Ampliar» next to a diagram, with the viewer it opens. */
export function ExpandDiagram({ title, content }: { title: string; content: DiagramContent }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button type="button" className="diagram-expand" aria-haspopup="dialog" onClick={() => setOpen(true)}>
        <Icon name="expand" /> Ampliar
      </button>
      {/* Out of the document, whose reading styles would reach the viewer. */}
      {open && createPortal(<DiagramViewer title={title} content={content} onClose={() => setOpen(false)} />, document.body)}
    </>
  );
}
