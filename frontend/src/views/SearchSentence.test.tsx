// Search by a sentence as it is drawn (board 73), over a fake API, in
// Pictures made a library folder: the list's last line, the chip "Looks
// like", Best match, the fit on the tiles, the read banner, the hint of a
// long sentence, and the error and the way to Models without a model.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, onTestFinished, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const SENTENCE = "a knight in red armour at dusk";

/** Pictures as a library folder, the sentence's model in use or not, files 101 to 103 fitting it; the toolbar, the strip and the folder drawn. */
async function drawn(ready = true) {
  const all = await startedApp(async (api) => {
    controlsOf(api).libraryFolder(4);
  });
  all.fake.search.sentence = {
    ready,
    tooLong: false,
    fit: new Map([
      [101, 0.64],
      [102, 0.97],
      [103, 0.08],
    ]),
  };
  const searching = await import("../searching");
  onTestFinished(searching.listen());
  const { Toolbar } = await import("./Toolbar");
  const { ScopeStrip } = await import("./SearchStrip");
  const { Folder } = await import("./Folder");
  render(
    <>
      <Toolbar />
      <ScopeStrip />
      <Folder />
    </>,
  );
  const field = await screen.findByRole("textbox", { name: "Search" });
  return { ...all, field };
}

describe("the list's last line", () => {
  it("offers the text typed as a sentence and makes the chip of it, ordered by Best match", async () => {
    const { s, field } = await drawn();
    const filtering = await import("../filtering");
    fireEvent.input(field, { target: { value: "x" } }); // a first search says the model is in use
    await vi.waitFor(() => expect(s.searched.value.search.sentence.ready).toBe(true));
    fireEvent.input(field, { target: { value: SENTENCE } });
    const list = await screen.findByRole("menu", { name: "Tags for the search" });
    const items = within(list).getAllByRole("menuitem");
    expect(items.at(-1)?.textContent).toContain(`Search by what the pictures show: "${SENTENCE}"`);
    fireEvent.click(items.at(-1) as HTMLElement);
    expect(await screen.findByRole("button", { name: `Take Looks like: ${SENTENCE} out of the search` })).toBeTruthy();
    await vi.waitFor(() => expect(s.searched.value.text).toBe(`like:"${SENTENCE}"`));
    expect(filtering.filter.value.bestMatch).toBe(true);
    expect(filtering.filter.value.text).toBe("");
    await vi.waitFor(() => expect(s.ids.value).toEqual([102, 101, 103]));
    expect(await screen.findByRole("radio", { name: "Best match" })).toBeTruthy();
  });

  it("searches the whole text by what the pictures show on Shift+Enter, its hint on the line (board 182)", async () => {
    const { s, field } = await drawn();
    const filtering = await import("../filtering");
    fireEvent.input(field, { target: { value: "x" } });
    await vi.waitFor(() => expect(s.searched.value.search.sentence.ready).toBe(true));
    fireEvent.input(field, { target: { value: SENTENCE } });
    const list = await screen.findByRole("menu", { name: "Tags for the search" });
    expect(within(list).getAllByRole("menuitem").at(-1)?.textContent).toContain("Shift Enter");
    fireEvent.keyDown(field, { key: "Enter", shiftKey: true });
    await vi.waitFor(() => expect(s.searched.value.text).toBe(`like:"${SENTENCE}"`));
    expect(filtering.filter.value.text).toBe("");
    expect(screen.queryByRole("menu", { name: "Tags for the search" })).toBeNull();
  });

  it("does nothing on Shift+Enter without the model, the list left open on its greyed line", async () => {
    const { s, field } = await drawn(false);
    const filtering = await import("../filtering");
    fireEvent.input(field, { target: { value: SENTENCE } });
    await vi.waitFor(() => expect(s.searched.value.text).toBe(SENTENCE));
    await screen.findByRole("menu", { name: "Tags for the search" });
    fireEvent.keyDown(field, { key: "Enter", shiftKey: true });
    expect(filtering.filter.value.terms).toEqual([]);
    expect(filtering.filter.value.text).toBe(SENTENCE);
    expect(screen.getByRole("menu", { name: "Tags for the search" })).toBeTruthy();
  });

  it("shows how well each tile fits, and how many images the model read", async () => {
    const { field } = await drawn();
    const filtering = await import("../filtering");
    fireEvent.input(field, { target: { value: `like:"${SENTENCE}" ` } });
    await vi.waitFor(() => expect(filtering.filter.value.terms.map((t) => t.key)).toEqual(["like"]));
    expect(await screen.findByText("97%")).toBeTruthy();
    expect(screen.getByText("8%")).toBeTruthy();
    expect(
      await screen.findByText("The 3 that fit best, of 3 images read in Pictures and its subfolders"),
    ).toBeTruthy();
  });

  it("disables the line without the model, and a typed sentence is an error with the way to Models", async () => {
    const { s, field } = await drawn(false);
    fireEvent.input(field, { target: { value: SENTENCE } });
    await vi.waitFor(() => expect(s.searched.value.text).toBe(SENTENCE)); // Go says no model reads it
    const list = await screen.findByRole("menu", { name: "Tags for the search" });
    const line = within(list).getAllByRole("menuitem").at(-1);
    expect(line?.textContent).toContain("Search by what the pictures show");
    expect(line?.textContent).toContain("Needs the image similarity model");
    expect(line?.hasAttribute("disabled")).toBe(true);
    fireEvent.input(field, { target: { value: `like:"${SENTENCE}" ` } });
    expect(await screen.findByText("Searching by what pictures show needs the image similarity model.")).toBeTruthy();
    expect(
      screen.getByText("Download the image similarity model in Models; pictures are found once they are read."),
    ).toBeTruthy();
    expect(s.ids.value).toEqual([]);
    fireEvent.click(screen.getByRole("button", { name: "Open Models" }));
    const tabs = await import("../tabs");
    const set = await import("../settings");
    await vi.waitFor(() => expect(tabs.activeTab()?.kind === "settings" && set.section.value === "models").toBe(true));
  });

  it("hints while the sentence searched is longer than the model reads", async () => {
    const { fake, field } = await drawn();
    fake.search.sentence.tooLong = true;
    fireEvent.input(field, { target: { value: `like:"${SENTENCE}" ` } });
    expect(await screen.findByText("The model reads about the first 40 words; the rest is left out.")).toBeTruthy();
  });

  it("searches no sentence while it is typed, only the words beside it", async () => {
    const { s, field } = await drawn();
    fireEvent.input(field, { target: { value: `golden like:"${SENTENCE}` } });
    await vi.waitFor(() => expect(s.searched.value.text).toBe("golden"));
    expect(s.searched.value.search.sentence.asked).toBe(false);
    fireEvent.input(field, { target: { value: `golden like:"${SENTENCE}" ` } });
    await vi.waitFor(() => expect(s.searched.value.text).toBe(`like:"${SENTENCE}" golden`));
    expect(s.searched.value.search.sentence.asked).toBe(true);
  });
});

describe("by the picture and by the description (board 86)", () => {
  /** The sentence searched by both sources: 102 found by both, 101 by the picture alone, 103 by its description alone. */
  async function both() {
    const all = await drawn();
    all.fake.search.sentence = {
      ...all.fake.search.sentence,
      sources: ["image", "caption"],
      described: 2,
      by: new Map([
        [101, [{ source: "image", estimate: 0.64 }]],
        [
          102,
          [
            { source: "image", estimate: 0.97 },
            { source: "caption", estimate: 0.71 },
          ],
        ],
        [103, [{ source: "caption", estimate: 0.08 }]],
      ]),
    };
    fireEvent.input(all.field, { target: { value: `like:"${SENTENCE}" ` } });
    await vi.waitFor(() => expect(all.s.searched.value.fitBy.size).toBe(3));
    return all;
  }

  it("shows the best estimate on each tile and the sources that found it under its name, each with its own", async () => {
    await both();
    await vi.waitFor(() => expect(screen.getAllByText("97%")).toHaveLength(2)); // the badge, the best of the two, and the picture's chip
    expect(screen.getByTitle("By the picture: 97%")).toBeTruthy();
    expect(screen.getByTitle("By the description: 71%")).toBeTruthy();
    expect(screen.getByTitle("By the description: 8%")).toBeTruthy();
    expect(screen.queryByRole("button", { name: /by one source/i })).toBeNull(); // no switch
  });

  it("says how many images have their description so far", async () => {
    await both();
    expect(
      await screen.findByText(
        "Descriptions are made for 2 of 3 images so far; the others are found by the picture alone.",
      ),
    ).toBeTruthy();
  });

  it("lists each source's estimate in the details view, a dash where it did not find the file", async () => {
    await both();
    const viewmode = await import("../viewmode");
    viewmode.setView("details");
    expect(await screen.findByText("From the description")).toBeTruthy();
    expect(screen.getByText("By the picture")).toBeTruthy();
    expect(screen.getByText("By the description")).toBeTruthy();
    const row = (await screen.findByText("file_103.png")).closest("[role=row]");
    expect(row?.textContent).toContain("—");
    expect(row?.textContent).toContain("8%");
  });
});
