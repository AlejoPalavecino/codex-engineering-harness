import { expect } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

const nav = () => screen.findByRole("navigation", { name: "Vistas del proyecto" });

/** The sidebar entry of a view; its badge is not part of the lookup. */
export async function viewButton(name: string): Promise<HTMLElement> {
  return within(await nav()).findByTitle(name);
}

export async function openView(name: string) {
  await userEvent.click(await viewButton(name));
}

export async function expectView(name: string) {
  await waitFor(async () => expect(await viewButton(name)).toHaveAttribute("aria-current", "page"));
}

export async function expectProject(name: string) {
  expect(await screen.findByRole("button", { name: `Proyecto: ${name}` })).toBeInTheDocument();
}

export async function selectProject(name: string) {
  await userEvent.click(await screen.findByRole("button", { name: /^Proyecto: / }));
  await userEvent.click(within(screen.getByRole("list", { name: "Proyectos" })).getByRole("button", { name }));
}
