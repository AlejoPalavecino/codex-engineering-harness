import { render } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { SessionsApi } from "./api";
import { TerminalPane, type TerminalHandle } from "./TerminalPane";

function fakeTerminal(): TerminalHandle {
  const sub = { dispose: vi.fn() };
  const term = {
    cols: 80,
    rows: 24,
    // The first fit happens on mount, before anyone listens for resizes.
    fit: vi.fn(() => {
      term.cols = 112;
      term.rows = 38;
    }),
    open: vi.fn(),
    write: vi.fn(),
    clear: vi.fn(),
    focus: vi.fn(),
    dispose: vi.fn(),
    onData: vi.fn(() => sub),
    onResize: vi.fn(() => sub),
    attachCustomKeyEventHandler: vi.fn(),
  };
  return term;
}

describe("TerminalPane · tamaño inicial", () => {
  it("envía el tamaño ajustado al montar y al reabrir la sesión", () => {
    const resize = vi.fn(async () => {});
    const api = {
      resize,
      onOutput: () => () => {},
      history: async () => "",
    } as unknown as SessionsApi;
    const pane = (isRunning: boolean) => (
      <TerminalPane api={api} sessionId="sess-1" isRunning={isRunning} createTerminal={fakeTerminal} />
    );

    const { rerender } = render(pane(true));
    expect(resize).toHaveBeenCalledTimes(1);
    expect(resize).toHaveBeenLastCalledWith("sess-1", 112, 38);

    rerender(pane(false));
    expect(resize).toHaveBeenCalledTimes(1);

    // Reopening starts a new process with the default size.
    rerender(pane(true));
    expect(resize).toHaveBeenCalledTimes(2);
    expect(resize).toHaveBeenLastCalledWith("sess-1", 112, 38);
  });
});
