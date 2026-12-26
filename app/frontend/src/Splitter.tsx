import { useRef, type KeyboardEvent, type PointerEvent } from "react";
import { clamp } from "./prefs";

interface Props {
  label: string;
  /** The line between two panels: vertical when they are side by side. */
  orientation: "vertical" | "horizontal";
  value: number;
  min: number;
  max: number;
  initial: number;
  /** The panel being sized is after the line, so moving towards it makes it smaller. */
  after?: boolean;
  onChange(n: number): void;
}

const step = 16;

/** Sizes a panel by dragging or with the arrows. Enter or a double click restores the initial size. */
export function Splitter({ label, orientation, value, min, max, initial, after, onChange }: Props) {
  const start = useRef<{ at: number; value: number } | null>(null);
  const vertical = orientation === "vertical";
  const sign = after ? -1 : 1;
  const at = (e: PointerEvent) => (vertical ? e.clientX : e.clientY);
  const set = (n: number) => onChange(clamp(n, min, max));

  function onKeyDown(e: KeyboardEvent) {
    const [less, more] = vertical ? ["ArrowLeft", "ArrowRight"] : ["ArrowUp", "ArrowDown"];
    const next =
      e.key === less ? value - step * sign
      : e.key === more ? value + step * sign
      : e.key === "Home" ? min
      : e.key === "End" ? max
      : e.key === "Enter" ? initial
      : null;
    if (next === null) return;
    e.preventDefault();
    set(next);
  }

  const stop = () => (start.current = null);

  return (
    <div
      role="separator"
      tabIndex={0}
      className={`splitter ${orientation}`}
      aria-label={label}
      aria-orientation={orientation}
      aria-valuenow={value}
      aria-valuemin={min}
      aria-valuemax={Math.max(min, max)}
      title="Arrastrá para cambiar el tamaño; doble clic lo restablece"
      onKeyDown={onKeyDown}
      onDoubleClick={() => set(initial)}
      onPointerDown={(e) => {
        if (e.button !== 0) return;
        e.currentTarget.setPointerCapture?.(e.pointerId);
        start.current = { at: at(e), value };
      }}
      onPointerMove={(e) => start.current && set(start.current.value + (at(e) - start.current.at) * sign)}
      onPointerUp={stop}
      onPointerCancel={stop}
      onLostPointerCapture={stop}
    />
  );
}
