// Search by colour's picker (board 78) and Like this palette's tab (board
// 80), as drawn over the fake API: the button disabled outside the library,
// the 24 swatches that pick and unpick, the arrows between them, the hex
// code and the recent colours; the tab named after the picture, its strip,
// each file's closeness in words, and the picture's colours not read yet.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { dupRow } from "../test/fakeDuplicates";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** The app in Pictures, a library folder or not, with the button drawn. */
async function picker(library: boolean) {
  const app = await startedApp(async (api) => {
    const { controlsOf } = await import("../test/fakeApi");
    if (library) controlsOf(api).libraryFolder(4);
  });
  const { ColourSearchButton } = await import("./ColourSearch");
  render(<ColourSearchButton />);
  return app;
}

describe("the colour picker", () => {
  it("is disabled outside the library, saying why", async () => {
    await picker(false);
    const button = screen.getByRole("button", { name: "Search by colour" });
    expect(button.getAttribute("aria-disabled")).toBe("true");
    expect(button.title).toBe("Search by colour works in library folders.");
  });

  it("picks and unpicks a swatch at once, staying open, and is pressed while a colour is in the line", async () => {
    await picker(true);
    const filtering = await import("../filtering");
    fireEvent.click(screen.getByRole("button", { name: "Search by colour" }));
    const grid = await screen.findByRole("group", { name: "Colours to search by" });
    const swatches = within(grid).getAllByRole("button");
    expect(swatches).toHaveLength(24);
    fireEvent.click(within(grid).getByRole("button", { name: "#2f6fb5" }));
    expect(filtering.filter.value.terms).toEqual([{ key: "color", value: "#2f6fb5", negated: false }]);
    const picked = await within(grid).findByRole("button", { name: "#2f6fb5", pressed: true });
    expect(picked.title).toBe("Take #2f6fb5 out of the search");
    expect(screen.getByRole("button", { name: "Search by colour" }).getAttribute("aria-pressed")).toBe("true");
    fireEvent.click(picked);
    expect(filtering.filter.value.terms).toEqual([]);
  });

  it("moves between the swatches with the arrows, one of them taking Tab", async () => {
    await picker(true);
    fireEvent.click(screen.getByRole("button", { name: "Search by colour" }));
    const grid = await screen.findByRole("group", { name: "Colours to search by" });
    const swatches = within(grid).getAllByRole("button");
    expect(swatches.filter((b) => b.tabIndex === 0)).toHaveLength(1);
    fireEvent.keyDown(swatches[0] ?? grid, { key: "ArrowDown" });
    expect(document.activeElement).toBe(swatches[8]);
    expect(swatches[8]?.tabIndex).toBe(0);
  });

  it("adds a typed hex code, which then shows among the recent colours", async () => {
    await picker(true);
    const filtering = await import("../filtering");
    fireEvent.click(screen.getByRole("button", { name: "Search by colour" }));
    const field = await screen.findByLabelText("Hex code");
    const add = screen.getByRole("button", { name: "Add" });
    expect(add.hasAttribute("disabled")).toBe(true);
    fireEvent.input(field, { target: { value: "B3402A" } });
    fireEvent.click(screen.getByRole("button", { name: "Add" }));
    expect(filtering.filter.value.terms).toEqual([{ key: "color", value: "#b3402a", negated: false }]);
    expect(await screen.findByRole("button", { name: /^#b3402a/ })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Clear the colours" }));
    expect(filtering.filter.value.terms).toEqual([]);
  });
});

/** The app with the tabs and find similar's tab drawn. */
async function paletteTab() {
  const app = await startedApp();
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  const { WindowStrip } = await import("./WindowStrip");
  const { Similar } = await import("./Similar");
  render(
    <>
      <WindowStrip />
      <Similar />
    </>,
  );
  const like = await import("../palettelike");
  return { ...app, like };
}

describe("Like this palette", () => {
  it("opens a tab named after the picture, its strip under the heading, each file's closeness in words", async () => {
    const app = await paletteTab();
    app.fake.palette.palettes.set(101, [{ hex: "#e9d8b4", share: 600 }]);
    app.fake.palette.like = () => ({
      made: true,
      files: [dupRow(901, "dune.png"), dupRow(902, "farm.png")],
      closeness: ["very_close", "somewhat"],
      palettes: [
        { file: 901, made: true, swatches: [{ hex: "#e4d2ab", share: 500 }], matched: "" },
        { file: 902, made: true, swatches: [{ hex: "#b59a7a", share: 400 }], matched: "" },
      ],
    });
    await app.like.likePaletteOf([dupRow(101, "ember.jpg")], { dir: 4, name: "Pictures" });
    expect(await screen.findByRole("tab", { name: /Palette like ember.jpg/ })).toBeTruthy();
    expect(await screen.findByRole("img", { name: "Palette of ember.jpg" })).toBeTruthy();
    const grid = await screen.findByLabelText("The files with a palette like it");
    expect(within(grid).getByTitle("dune.png: very close in colour")).toBeTruthy();
    expect(within(grid).getByTitle("farm.png: somewhat alike in colour")).toBeTruthy();
    expect(app.api.paletteLike).toHaveBeenCalledWith(101, "library", 4);
  });

  it("says the picture's colours are not read yet, with the way to the Queue", async () => {
    const app = await paletteTab();
    await app.like.likePaletteOf([dupRow(101, "ember.jpg")]);
    expect(await screen.findByText("The colours of this image are not read yet")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Open the Queue" })).toBeTruthy();
  });
});
