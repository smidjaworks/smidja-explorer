// The viewer's Colours (board 79), drawn in the viewer over a fake API on
// file 260, a PNG of Art: the palette, a press that searches by a colour in
// a new tab, the colour's menu and Ctrl+C, the fold kept, Like this
// palette in the bar, and the states not read yet, none and could not load.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { PaletteSwatch } from "../api";
import { freshApi } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const warm: PaletteSwatch[] = [
  { hex: "#e9d8b4", share: 340 },
  { hex: "#2f3b4a", share: 230 },
  { hex: "#b3402a", share: 90 },
];

/** The viewer drawn on file 260, whose palette is `swatches` (none: not read yet). */
async function opened(swatches?: PaletteSwatch[]) {
  const { api, fake } = await freshApi();
  if (swatches) fake.palette.palettes.set(260, swatches);
  const s = await import("../state");
  const v = await import("../viewer");
  const tabs = await import("../tabs");
  const { Viewer } = await import("./Viewer");
  const meta = await import("../metadata");
  meta.takePanel({ ...meta.panel.value, colours: true }); // folded at first since board 102
  await s.openDir(5);
  v.open(260);
  const view = render(<Viewer />);
  await screen.findByText("file_260.png", { selector: ".viewer__name" });
  const part = await screen.findByRole("region", { name: "Colours" });
  const filtering = await import("../filtering");
  return { api, fake, s, tabs, view, part, filtering };
}

describe("the viewer's colours", () => {
  it("shows each colour with its code and share, largest first", async () => {
    const { part } = await opened(warm);
    const first = await within(part).findByRole("button", { name: /^#e9d8b4\s*34%$/ });
    expect(first.textContent).toBe("#e9d8b434%");
    const strip = within(part).getByRole("group", { name: "Palette of file_260.png" });
    expect(
      within(strip)
        .getAllByRole("button")
        .map((b) => b.title),
    ).toEqual(["#e9d8b4 · 34%. Search by it", "#2f3b4a · 23%. Search by it", "#b3402a · 9%. Search by it"]);
    expect(within(part).queryByRole("button", { name: "Like this palette" })).toBeNull();
    expect(screen.getByRole("button", { name: "Like this palette" }).hasAttribute("disabled")).toBe(false);
  });

  it("searches the whole library by a colour pressed, in a new tab of the picture's folder", async () => {
    const { api, tabs, part, filtering } = await opened(warm);
    const before = tabs.tabs.value.length;
    fireEvent.click(await within(part).findByRole("button", { name: /^#b3402a\s*9%$/ }));
    await vi.waitFor(() => expect(tabs.tabs.value.length).toBe(before + 1));
    await vi.waitFor(() =>
      expect(filtering.filter.value.terms).toEqual([{ key: "color", value: "#b3402a", negated: false }]),
    );
    expect(filtering.filter.value.scope).toBe("library");
    expect(filtering.filter.value.bestMatch).toBe(true);
    expect(api.saveRecentColour).toHaveBeenCalledWith("#b3402a");
  });

  it("copies a colour's code from its menu and with Ctrl+C, and says so", async () => {
    const { api, part } = await opened(warm);
    const swatch = await within(part).findByRole("button", { name: /^#2f3b4a\s*23%$/ });
    fireEvent.contextMenu(swatch);
    const menu = await screen.findByRole("menu", { name: "#2f3b4a" });
    expect(
      within(menu)
        .getAllByRole("menuitem")
        .map((m) => m.textContent),
    ).toEqual(["Search by this colourEnter", "Copy #2f3b4aCtrl C"]);
    fireEvent.click(within(menu).getByRole("menuitem", { name: /Copy/ }));
    await vi.waitFor(() => expect(api.copyText).toHaveBeenCalledWith("#2f3b4a"));
    fireEvent.keyDown(swatch, { key: "c", ctrlKey: true });
    await vi.waitFor(() => expect(api.copyText).toHaveBeenCalledTimes(2));
  });

  it("folds, and the panel keeps it folded", async () => {
    const { api, part } = await opened(warm);
    fireEvent.click(within(part).getByRole("button", { name: "Colours" }));
    await vi.waitFor(() => expect(api.savePanel).toHaveBeenLastCalledWith(expect.objectContaining({ colours: false })));
    expect(within(part).queryByRole("button", { name: /^#e9d8b4\s*34%$/ })).toBeNull();
    expect(await within(part).findByText("3 colours")).toBeTruthy();
  });

  it("says the colours are not read yet, Like this palette disabled, and fills in once the job has read them", async () => {
    const { fake, part } = await opened();
    expect(await within(part).findByText("Not read yet")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Like this palette" }).getAttribute("aria-disabled")).toBe("true");
    fake.palette.palettes.set(260, warm);
    const palettes = await import("../palettes");
    palettes.readAgain();
    expect(await within(part).findByRole("button", { name: /^#e9d8b4\s*34%$/ })).toBeTruthy();
  });

  it("shows the empty strip for an image with no colours, and Try again when the colours could not be loaded", async () => {
    const { fake, part } = await opened([]);
    expect(await within(part).findByRole("img", { name: "No colours" })).toBeTruthy();
    fake.palette.fails = new Error("The library cannot be read.");
    const palettes = await import("../palettes");
    palettes.readAgain();
    expect(await within(part).findByText("The colours could not be loaded.")).toBeTruthy();
    fake.palette.fails = null;
    fireEvent.click(within(part).getByRole("button", { name: "Try again" }));
    expect(await within(part).findByRole("img", { name: "No colours" })).toBeTruthy();
  });
});
