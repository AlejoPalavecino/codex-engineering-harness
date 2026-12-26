import { useCallback, useEffect, useState } from "react";

/** Layout preferences live in the window's local storage; without it they last until the app closes. */
export function readPref(key: string): string | null {
  try {
    return window.localStorage.getItem(key);
  } catch {
    return null;
  }
}

export function savePref(key: string, value: string) {
  try {
    window.localStorage.setItem(key, value);
  } catch {
    // Storage may be disabled.
  }
}

export const clamp = (n: number, min: number, max: number) => Math.min(Math.max(n, min), Math.max(min, max));

/** A whole number kept within its limits; a missing or invalid value is the initial one. */
export function useNumberPref(key: string, initial: number, min: number, max: number): [number, (n: number) => void] {
  const [value, setValue] = useState(() => {
    const saved = Number(readPref(key) ?? NaN);
    return Number.isFinite(saved) ? clamp(Math.round(saved), min, max) : initial;
  });
  const set = useCallback(
    (n: number) => {
      const next = clamp(Math.round(n), min, max);
      setValue(next);
      savePref(key, String(next));
    },
    [key, min, max],
  );
  return [value, set];
}

const narrowQuery = "(max-width: 1100px)";
const railKey = "chuli.sidebar.rail";

/**
 * Whether the sidebar shows only icons. The choice made in a wide window is
 * remembered; a narrow one always starts with icons and can be opened.
 */
export function useSidebarRail(): [boolean, () => void] {
  const [narrow, setNarrow] = useState(() => window.matchMedia?.(narrowQuery).matches ?? false);
  const [wideRail, setWideRail] = useState(() => readPref(railKey) === "true");
  const [narrowRail, setNarrowRail] = useState(true);

  useEffect(() => {
    const query = window.matchMedia?.(narrowQuery);
    if (!query) return;
    const onChange = () => {
      setNarrow(query.matches);
      setNarrowRail(true);
    };
    query.addEventListener("change", onChange);
    return () => query.removeEventListener("change", onChange);
  }, []);

  const toggle = useCallback(() => {
    if (narrow) return setNarrowRail((v) => !v);
    savePref(railKey, String(!wideRail));
    setWideRail(!wideRail);
  }, [narrow, wideRail]);

  return [narrow ? narrowRail : wideRail, toggle];
}
