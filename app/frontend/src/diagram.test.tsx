import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { DiagramViewer, fitZoom, nextZoom } from "./DiagramViewer";
import { Markdown } from "./Markdown";

const svg = '<svg viewBox="0 0 400 200"><text>Reserva</text></svg>';
const zoom = () => screen.getByRole("status", { name: "Zoom actual" }).textContent;

describe("Diagrama ampliado (REQ-005)", () => {
  it("se abre desde el documento, hace zoom con teclado y se cierra devolviendo el foco", async () => {
    render(<Markdown body={"```mermaid\nflowchart LR\n```"} docPath="docs/a.md" onNavigate={vi.fn()} onOpenExternal={vi.fn()} renderMermaid={async () => ({ svg })} />);
    const open = await screen.findByRole("button", { name: "Ampliar" });
    await userEvent.click(open);
    const dialog = screen.getByRole("dialog", { name: "Diagrama de docs/a.md" });
    expect(dialog.querySelector("svg")).not.toBeNull();
    expect(screen.getByRole("button", { name: "Cerrar" })).toHaveFocus();
    // jsdom has no layout: fitting falls back to 100 %.
    expect(zoom()).toBe("100%");
    await userEvent.keyboard("+");
    expect(zoom()).toBe("125%");
    expect(dialog.querySelector(".diagram-sheet")).toHaveStyle({ width: "500px", height: "250px" });
    await userEvent.keyboard("--");
    expect(zoom()).toBe("75%");
    await userEvent.keyboard("0");
    expect(screen.getByRole("button", { name: "Ajustar" })).toHaveAttribute("aria-pressed", "true");
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(open).toHaveFocus();
  });

  it("muestra una imagen con su tamaño real", () => {
    render(<DiagramViewer title="Mapa" content={{ image: "data:image/png;base64,AA==" }} onClose={vi.fn()} />);
    const img = screen.getByRole("img", { name: "Mapa" });
    Object.defineProperties(img, { naturalWidth: { value: 300 }, naturalHeight: { value: 100 } });
    fireEvent.load(img);
    expect(document.querySelector(".diagram-sheet")).toHaveStyle({ width: "300px", height: "100px" });
  });

  it("ajusta al lado que limita y desde un ajuste sigue al paso más cercano", () => {
    expect(fitZoom({ width: 2000, height: 500 }, { width: 1000, height: 800 })).toBe(0.5);
    expect(fitZoom({ width: 100, height: 1600 }, { width: 1000, height: 800 })).toBe(0.5);
    expect(fitZoom({ width: 10, height: 10 }, { width: 1000, height: 800 })).toBe(2);
    expect(nextZoom(0.63, 1)).toBe(0.75);
    expect(nextZoom(0.63, -1)).toBe(0.5);
    expect(nextZoom(0.1, -1)).toBe(0.1);
    expect(nextZoom(4, 1)).toBe(4);
  });
});
