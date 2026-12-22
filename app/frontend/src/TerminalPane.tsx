import { useEffect, useRef } from "react";
import { FitAddon } from "@xterm/addon-fit";
import { Terminal } from "@xterm/xterm";
import "@xterm/xterm/css/xterm.css";
import type { SessionsApi } from "./api";

export interface TerminalDisposable {
  dispose(): void;
}

/** Minimal xterm interface abstracted so Vitest can pass deterministic handles in jsdom. */
export interface TerminalHandle {
  cols: number;
  rows: number;
  open(container: HTMLElement): void;
  write(data: string): void;
  clear(): void;
  focus(): void;
  dispose(): void;
  fit(): void;
  onData(cb: (data: string) => void): TerminalDisposable;
  onResize(cb: (size: { cols: number; rows: number }) => void): TerminalDisposable;
  attachCustomKeyEventHandler(handler: (ev: KeyboardEvent) => boolean): void;
}

export function createXtermHandle(): TerminalHandle {
  const term = new Terminal({
    cursorBlink: true,
    fontSize: 13,
    lineHeight: 1.35,
    fontFamily: '"Cascadia Mono", "Cascadia Code", "JetBrains Mono", Consolas, ui-monospace, monospace',
    scrollback: 5000,
    theme: {
      background: "#090d0a",
      foreground: "#e6eee4",
      cursor: "#5fe07c",
      cursorAccent: "#05210c",
      selectionBackground: "rgba(95, 224, 124, 0.28)",
      black: "#0c110d",
      brightBlack: "#667867",
      green: "#5fe07c",
      brightGreen: "#7aea92",
      yellow: "#f2c14e",
      brightYellow: "#f6d278",
      red: "#ff8a80",
      brightRed: "#ffab91",
      white: "#e6eee4",
      brightWhite: "#f4f8f2",
      cyan: "#7dd3b0",
      brightCyan: "#a1e6c9",
      blue: "#80bfff",
      magenta: "#e9d8b4",
    },
  });
  const fitAddon = new FitAddon();
  term.loadAddon(fitAddon);

  return {
    get cols() {
      return term.cols;
    },
    get rows() {
      return term.rows;
    },
    open: (el) => term.open(el),
    write: (data) => term.write(data),
    clear: () => term.clear(),
    focus: () => term.focus(),
    dispose: () => term.dispose(),
    fit: () => fitAddon.fit(),
    onData: (cb) => term.onData(cb),
    onResize: (cb) => term.onResize(cb),
    attachCustomKeyEventHandler: (fn) => term.attachCustomKeyEventHandler(fn),
  };
}

interface TerminalPaneProps {
  api: SessionsApi;
  sessionId: string;
  isRunning: boolean;
  onEscapeFocus?: () => void;
  createTerminal?: () => TerminalHandle;
}

let pendingTerminalFocusSessionId: string | null = null;
const terminalFocusListeners = new Set<(sessionId: string) => void>();

/** Requests focusing the mounted or soon-to-mount xterm instance for sessionId without writing PTY bytes. */
export function requestTerminalFocus(sessionId: string): void {
  pendingTerminalFocusSessionId = sessionId;
  terminalFocusListeners.forEach((listener) => listener(sessionId));
}

export function clearPendingTerminalFocus(): void {
  pendingTerminalFocusSessionId = null;
}

export function TerminalPane({
  api,
  sessionId,
  isRunning,
  onEscapeFocus,
  createTerminal = createXtermHandle,
}: TerminalPaneProps) {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const termRef = useRef<TerminalHandle | null>(null);
  const runningRef = useRef(isRunning);
  const escapeRef = useRef(onEscapeFocus);

  useEffect(() => {
    runningRef.current = isRunning;
  }, [isRunning]);

  useEffect(() => {
    escapeRef.current = onEscapeFocus;
  }, [onEscapeFocus]);

  useEffect(() => {
    const container = hostRef.current;
    if (!container) return;

    const term = createTerminal();
    termRef.current = term;
    term.open(container);
    try {
      term.fit();
    } catch {
      // Ignore layout fit errors when container is detached or 0x0 in headless tests.
    }

    const consumeFocusRequest = (targetId: string) => {
      if (targetId !== sessionId) return;
      pendingTerminalFocusSessionId = null;
      term.focus();
    };
    terminalFocusListeners.add(consumeFocusRequest);
    if (pendingTerminalFocusSessionId === sessionId) {
      consumeFocusRequest(sessionId);
    }

    term.attachCustomKeyEventHandler((ev: KeyboardEvent) => {
      if (ev.type === "keydown" && ev.shiftKey && ev.key === "Escape") {
        ev.preventDefault();
        (document.activeElement as HTMLElement | null)?.blur?.();
        escapeRef.current?.();
        return false;
      }
      return true;
    });

    let cancelled = false;
    let historyReady = false;
    const earlyChunks: string[] = [];

    const offOutput = api.onOutput((ev) => {
      if (ev.sessionID !== sessionId) return;
      if (!historyReady) {
        earlyChunks.push(ev.data);
        return;
      }
      term.write(ev.data);
    });

    void api
      .history(sessionId)
      .then((hist) => {
        if (cancelled) return;
        historyReady = true;
        if (hist) {
          term.write(hist);
        }
        if (earlyChunks.length > 0) {
          const joined = earlyChunks.join("");
          earlyChunks.length = 0;
          if (!hist || !hist.endsWith(joined)) {
            term.write(joined);
          }
        }
      })
      .catch(() => {
        if (cancelled) return;
        historyReady = true;
        if (earlyChunks.length > 0) {
          term.write(earlyChunks.join(""));
          earlyChunks.length = 0;
        }
      });

    const dataSub = term.onData((data) => {
      if (!runningRef.current) return;
      void api.write(sessionId, data);
    });

    const resizeSub = term.onResize(({ cols, rows }) => {
      if (!runningRef.current || cols <= 0 || rows <= 0) return;
      void api.resize(sessionId, cols, rows);
    });

    let observer: ResizeObserver | null = null;
    if (typeof ResizeObserver !== "undefined") {
      observer = new ResizeObserver(() => {
        if (cancelled) return;
        try {
          term.fit();
        } catch {
          // Ignore transient resize errors.
        }
      });
      observer.observe(container);
    }

    return () => {
      cancelled = true;
      terminalFocusListeners.delete(consumeFocusRequest);
      observer?.disconnect();
      dataSub.dispose();
      resizeSub.dispose();
      offOutput();
      termRef.current = null;
      term.dispose();
    };
  }, [api, sessionId, createTerminal]);

  // Every process starts at the default PTY size and the first fit runs before
  // onResize is registered, so the current size is sent once per started process.
  useEffect(() => {
    const term = termRef.current;
    if (!isRunning || !term || term.cols <= 0 || term.rows <= 0) return;
    void api.resize(sessionId, term.cols, term.rows).catch(() => {
      // The process may have just exited; the session state reports that.
    });
  }, [api, sessionId, createTerminal, isRunning]);

  return (
    <div className="terminal-wrap">
      <div
        ref={hostRef}
        className="terminal-host"
        role="region"
        aria-label={`Terminal de sesión ${sessionId}`}
      />
    </div>
  );
}
