// A tab's menu in the window's strip (board 148) over a fake API: a right
// click opens it, its commands pin, unpin and close, and a pinned tab has
// no close button.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { pathOf } from "../test/fakeApi";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The app with three folder tabs (Pictures, Art, Downloads), the last shown, and the strip drawn. */
async function started() {
  const app = await startedApp();
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  await vi.waitFor(() => expect(app.s.location.value?.dir.id).toBe(4));
  await vi.waitFor(() => expect(app.s.busy.value).toBe(false));
  await tabs.openFolder(pathOf(5), "Art");
  await tabs.openFolder(pathOf(7), "Downloads");
  const { WindowStrip } = await import("./WindowStrip");
  render(<WindowStrip />);
  return { ...app, tabs };
}

/** The strip's tabs, by what a screen reader hears. */
const names = (): (string | null)[] =>
  screen.getAllByRole("tab").map((tab) => tab.getAttribute("aria-label") ?? tab.textContent);

/** Opens the menu of the tab at a place, and returns it. */
function menuOf(place: number): HTMLElement {
  const tab = screen.getAllByRole("tab")[place];
  if (!tab) throw new Error(`no tab at ${place}`);
  fireEvent.contextMenu(tab, { clientX: 30, clientY: 10 });
  return screen.getByRole("menu");
}

/** The menu's commands, in order. */
const itemsOf = (menu: HTMLElement): HTMLButtonElement[] => [
  ...menu.querySelectorAll<HTMLButtonElement>('[role="menuitem"]'),
];

/** The words of a command, without its key. */
const wordsOf = (item: HTMLElement): string | null => item.querySelector("span")?.textContent ?? null;

/** The menu's commands that can run, by their words. */
const usable = (menu: HTMLElement): (string | null)[] =>
  itemsOf(menu)
    .filter((item) => !item.disabled)
    .map(wordsOf);

/** Chooses a command of the menu by its words. */
function choose(menu: HTMLElement, words: string): void {
  const item = itemsOf(menu).find((x) => wordsOf(x) === words);
  if (!item) throw new Error(`no command ${words}`);
  fireEvent.click(item);
}

describe("a tab's menu in the strip", () => {
  it("opens on a right click, named by the tab, with a side greyed where no tab is", async () => {
    await started();
    const menu = menuOf(0);
    expect(screen.getByRole("menu", { name: "Tab Pictures" })).not.toBeNull();
    expect(itemsOf(menu).map(wordsOf)).toEqual([
      "Pin tab",
      "Close tab",
      "Close other tabs",
      "Close tabs to the left",
      "Close tabs to the right",
    ]);
    expect(usable(menu)).toEqual(["Pin tab", "Close tab", "Close other tabs", "Close tabs to the right"]);
    expect(itemsOf(menu)[1]?.querySelector("kbd")).toBeNull();
  });

  it("writes Ctrl W beside Close on the tab in front alone, the one the key closes", async () => {
    await started();
    expect(itemsOf(menuOf(2))[1]?.querySelector("kbd")?.textContent).toBe("Ctrl W");
  });

  it("pins a tab to the left end without a close button, and unpins it", async () => {
    await started();
    choose(menuOf(2), "Pin tab");
    expect(screen.queryByRole("menu")).toBeNull();
    expect(names()).toEqual(["Downloads, pinned", "Pictures", "Art"]);
    expect(screen.queryByRole("button", { name: "Close Downloads" })).toBeNull();
    expect(screen.getByRole("button", { name: "Close Art" })).not.toBeNull();
    const menu = menuOf(0);
    expect(usable(menu)).toEqual(["Unpin tab", "Close other tabs", "Close tabs to the right"]);
    choose(menu, "Unpin tab");
    expect(names()).toEqual(["Downloads", "Pictures", "Art"]);
    expect(screen.getByRole("button", { name: "Close Downloads" })).not.toBeNull();
  });

  it("closes the tabs to the right, to the left and the others, but a pinned one", async () => {
    const { tabs } = await started();
    choose(menuOf(1), "Close tabs to the right");
    expect(names()).toEqual(["Pictures", "Art"]);
    await tabs.openFolder(pathOf(7), "Downloads");
    choose(menuOf(0), "Pin tab");
    choose(menuOf(2), "Close other tabs");
    expect(names()).toEqual(["Pictures, pinned", "Downloads"]);
    expect(usable(menuOf(1))).toEqual(["Pin tab", "Close tab"]);
  });

  it("leaves a pinned tab open at Ctrl+W", async () => {
    await started();
    choose(menuOf(2), "Pin tab");
    fireEvent.keyDown(window, { key: "w", ctrlKey: true });
    expect(names()).toEqual(["Downloads, pinned", "Pictures", "Art"]);
  });

  it("closes on Escape and changes nothing", async () => {
    await started();
    menuOf(1);
    fireEvent.keyDown(screen.getByRole("menu"), { key: "Escape" });
    expect(screen.queryByRole("menu")).toBeNull();
    expect(names()).toEqual(["Pictures", "Art", "Downloads"]);
  });
});
