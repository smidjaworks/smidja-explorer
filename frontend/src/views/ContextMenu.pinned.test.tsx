// Pins the context menu's lines, in their order, each with its key hint, as
// they were before the menus read the command registry (commands.ts): on a
// file, on several, on a folder, and on the empty part of the folder. The
// list is a file; a line or a hint that changes shows as a difference.

import { cleanup, render, screen } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

afterEach(cleanup);

/** The lines of the open menu as text: a rule, or a line's parts (its label, then its hint) with whether it is greyed. */
function lines(): string[] {
  const menu = screen.getAllByRole("menu")[0];
  return Array.from(menu?.children ?? []).map((row) => {
    if (row.tagName === "HR") return "-";
    const button = row.tagName === "BUTTON" ? row : row.querySelector("button");
    const parts = Array.from(button?.children ?? []).map((part) => part.textContent ?? "");
    return parts.join("\t") + (button?.hasAttribute("disabled") ? "\t(off)" : "");
  });
}

/** The menu opened by a right click on the entries at `picked` (the last is under the pointer); none is the empty part. */
async function menuOn(picked: readonly number[]): Promise<string[]> {
  await startedApp();
  const act = await import("../actions");
  const { ContextMenu } = await import("./ContextMenu");
  picked.forEach((index, i) => act.click(index, { ctrlKey: i > 0, shiftKey: false }));
  act.openMenu(picked[picked.length - 1] ?? -1, { x: 10, y: 10 });
  render(<ContextMenu />);
  await screen.findAllByRole("menu");
  return lines();
}

describe("the context menu", () => {
  it("has the lines and hints pinned before the registry", async () => {
    const menus: Record<string, string[]> = {};
    menus["on a file"] = await menuOn([2]);
    cleanup();
    menus["on two files"] = await menuOn([2, 3]);
    cleanup();
    menus["on a folder"] = await menuOn([0]);
    cleanup();
    menus["on the empty part"] = await menuOn([]);
    const text = Object.entries(menus)
      .map(([name, rows]) => `${name}\n${rows.map((r) => `  ${r}`).join("\n")}\n`)
      .join("\n");
    await expect(text).toMatchFileSnapshot("../test/pinned/contextmenu.txt");
  });

  it("says why Compare is greyed in muted words, not as a key", async () => {
    await menuOn([2]);
    const compare = screen.getByRole("menuitem", { name: "Compare the picked" });
    expect(compare.hasAttribute("disabled")).toBe(true);
    expect(compare.querySelector("kbd")).toBeNull();
    expect(compare.querySelector(".ap-menu__reason")?.textContent).toBe("Compare takes 2 to 4 files: 1 is picked");
  });
});
