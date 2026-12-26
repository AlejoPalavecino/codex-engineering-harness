import "@testing-library/jest-dom/vitest";

// jsdom has <dialog> but not its modal methods.
HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) {
  this.setAttribute("open", "");
};
HTMLDialogElement.prototype.close ??= function (this: HTMLDialogElement) {
  this.removeAttribute("open");
};

// jsdom has no pointer events; the mouse ones carry what the app reads.
globalThis.PointerEvent ??= class extends MouseEvent {} as typeof PointerEvent;
