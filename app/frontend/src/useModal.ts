import { useLayoutEffect, useRef } from "react";

/**
 * Opens a <dialog> as modal while mounted. Unmounting gives focus back to
 * whatever had it; a later effect can still move it somewhere better.
 */
export function useModal() {
  const ref = useRef<HTMLDialogElement>(null);
  useLayoutEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    const previous = document.activeElement as HTMLElement | null;
    dialog.showModal();
    dialog.querySelector<HTMLElement>("[data-autofocus]")?.focus();
    return () => {
      dialog.close();
      previous?.focus?.();
    };
  }, []);
  return ref;
}
