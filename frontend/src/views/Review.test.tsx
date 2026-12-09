// The review screen as it is drawn (design board 4), over a fake API: the
// sidebar row that opens its tab, the box "All N" and the ticked buttons,
// the question before more than 100 files, the keys, and nothing to review,
// with or without a tagging model (board 162).

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { modelOf, modelsStateOf } from "../test/fakeModels";
import { reviewFiles, reviewGroup } from "../test/fakeReview";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const ids = (from: number, count: number): number[] => Array.from({ length: count }, (_, i) => from + i);

/** The app with "portrait" suggested on `count` files, the sidebar, the screen and the toast drawn. */
async function started(count: number) {
  const app = await startedApp();
  if (count > 0) {
    app.fake.review.groups.set("suggested", [
      reviewGroup("suggested", "30", { tags: [30], name: "portrait", files: count }),
    ]);
    app.fake.review.files.set("suggested:30", reviewFiles(ids(1000, count)));
  }
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  const review = await import("../review");
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  review.listen();
  const { Sidebar } = await import("./Sidebar");
  const { Review } = await import("./Review");
  const { Notice } = await import("./Notice");
  const { PictureMenu } = await import("./PictureMenu");
  render(
    <>
      <Sidebar />
      <Review />
      <Notice />
      <PictureMenu />
    </>,
  );
  return { ...app, review, tabs };
}

/** Opens the tab from the sidebar and waits for the group. */
async function open(count: number): Promise<void> {
  fireEvent.click(await screen.findByRole("button", { name: /To review/ }));
  await screen.findByRole("button", { name: `Confirm ${count}` });
}

describe("Find similar on Review's pictures (board 71)", () => {
  it("starts each picture's menu with Open, Find similar and Show in Explorer, per picture only", async () => {
    const { review, tabs } = await started(5);
    await open(5);
    const grid = screen.getByRole("list", { name: /portrait/ });
    await vi.waitFor(() => expect(within(grid).getAllByRole("button", { name: "Find similar" }).length).toBe(5));
    const tile = grid.querySelectorAll<HTMLElement>(".review__tile")[1];
    if (!tile) throw new Error("no second tile");
    fireEvent.contextMenu(tile);
    const menu = await screen.findByRole("menu");
    const lines = within(menu).getAllByRole("menuitem");
    expect(lines.map((m) => m.textContent)).toEqual([
      "OpenEnter",
      "Find similarShift S",
      "Like this palette",
      "Show in Explorer",
    ]);
    expect(review.cursor.value).toBe(1);
    fireEvent.click(lines[1] ?? menu);
    await vi.waitFor(() => expect(tabs.similarShown()).toBeDefined());
    expect(screen.queryByText("Find images like these")).toBeNull();
  });

  it("finds similar to the file under the cursor with Shift+S, the screen kept as it was", async () => {
    const { api, review } = await started(5);
    await open(5);
    await vi.waitFor(() => expect(review.heldRows().length).toBe(5));
    fireEvent.keyDown(window, { key: "S", shiftKey: true });
    await vi.waitFor(() => expect(api.findSimilar).toHaveBeenCalled());
    expect(vi.mocked(api.findSimilar).mock.calls[0]?.[0].files).toEqual([1000]);
    expect(review.ticked.value.size).toBe(5);
  });
});

describe("the review screen", () => {
  it("opens from the sidebar row with the count, every file ticked", async () => {
    await started(5);
    await open(5);
    const all = screen.getByRole("checkbox", { name: "All 5" });
    expect(all).toHaveProperty("checked", true);
  });

  it("lists the groups as a Table, each kind under its heading with its count, sure and files at the right", async () => {
    await started(5);
    await open(5);
    const table = screen.getByRole("grid", { name: "Groups to review" });
    const kind = within(table).getAllByRole("rowgroup")[0];
    expect(kind?.querySelector(".ap-heading")?.textContent).toContain("1");
    const row = within(kind ?? table).getByRole("row");
    expect(row.getAttribute("aria-selected")).toBe("true");
    expect(within(table).getAllByRole("columnheader")[2]?.getAttribute("aria-sort")).toBe("descending");
  });

  it("makes All N mixed when a file is unticked, and says the unticked stay suggested", async () => {
    const { review } = await started(5);
    await open(5);
    review.toggleTick(1002);
    await screen.findByRole("button", { name: "Confirm 4" });
    expect(screen.getByRole("checkbox", { name: "All 5" }).getAttribute("aria-checked")).toBe("mixed");
    expect(screen.getByText("1 unticked stays suggested")).toBeTruthy();
  });

  it("unticks a run with a click on a box and Shift and a click on a tile, Ctrl ticks one, Ctrl+A in the files ticks all (board 109)", async () => {
    await started(6);
    await open(6);
    const grid = screen.getByRole("list", { name: /portrait/ });
    const tiles = grid.querySelectorAll<HTMLElement>(".review__tile");
    const box = tiles[1]?.querySelector<HTMLElement>(".ap-tile__tick input");
    if (!box || !tiles[4] || !tiles[2]) throw new Error("no tiles");
    fireEvent.click(box); // the 2nd unticked: the anchor
    await screen.findByRole("button", { name: "Confirm 5" });
    fireEvent.click(tiles[4], { shiftKey: true }); // the 2nd to the 5th take its state
    await screen.findByRole("button", { name: "Confirm 2" });
    fireEvent.click(tiles[2], { ctrlKey: true });
    await screen.findByRole("button", { name: "Confirm 3" });
    fireEvent.keyDown(grid, { key: "a", ctrlKey: true });
    await screen.findByRole("button", { name: "Confirm 6" });
    const boxOf = (i: number): HTMLElement | null | undefined =>
      tiles[i]?.querySelector<HTMLElement>(".ap-tile__tick input");
    fireEvent.click(boxOf(0) ?? grid); // the 1st unticked: the anchor
    fireEvent.click(boxOf(2) ?? grid, { shiftKey: true }); // a run from its box, its own tick not flipped
    await screen.findByRole("button", { name: "Confirm 3" });
  });

  it("confirms the ticked files with A and says so in a toast", async () => {
    const { api } = await started(5);
    await open(5);
    fireEvent.keyDown(window, { key: "a" });
    await screen.findByText("portrait confirmed on 5 files");
    expect(api.confirmTag).toHaveBeenCalledTimes(1);
  });

  it("rejects 377 files at once, without asking (ADR 0046 §9), and the toast offers Undo", async () => {
    const { api } = await started(377);
    await open(377);
    fireEvent.click(screen.getByRole("button", { name: "Reject 377" }));
    await vi.waitFor(() => expect(api.rejectTag).toHaveBeenCalledTimes(1));
    expect(screen.queryByRole("dialog")).toBeNull();
    fireEvent.click(await screen.findByRole("button", { name: "Undo" }));
    await vi.waitFor(() => expect(api.undo).toHaveBeenCalledTimes(1));
  });

  it("shows the files in the subtitle, the group's percentage and where its files were found", async () => {
    const app = await started(0);
    const files = [
      ...reviewFiles(ids(1000, 3), 0.9, ["sidecar"]),
      ...reviewFiles([1003], 0.7, ["filename", "sidecar"]),
    ];
    app.fake.review.groups.set("suggested", [
      reviewGroup("suggested", "30", { tags: [30], name: "portrait", files: 4, score: 0.85 }),
    ]);
    app.fake.review.files.set("suggested:30", files);
    app.review.recount();
    await open(4);
    expect(screen.getByTitle("Tags suggested for 4 files in the library folders")).toBeTruthy(); // the about line is the title's tooltip (board 171)
    expect(screen.getByText("85%")).toBeTruthy();
    const found = screen.getByRole("group", { name: "Found from" });
    expect([...found.querySelectorAll(".ap-source")].map((c) => [c.textContent, c.getAttribute("title")])).toEqual([
      ["Sidecar", "On 4 files"],
      ["File name", "On 1 file"],
    ]);
  });

  it("follows each item on the file under the cursor with its sources (board 60)", async () => {
    const app = await started(2);
    app.fake.review.onFile.set(1000, {
      file: 1000,
      due: false,
      entries: [
        {
          kind: "suggested",
          key: ",30,",
          item: 0,
          type: "general",
          name: "",
          score: 0.9,
          disagreed: [],
          candidates: [
            {
              tag: 30,
              score: 0.9,
              evidence: [
                { producer: "filename", format: "", from: "", text: "portrait", score: 0.5 },
                { producer: "sidecar", format: "txt", from: "tag", text: "portrait", score: 0.8 },
              ],
            },
          ],
        },
      ],
    });
    await open(2);
    const sources = await screen.findByRole("group", { name: /^Where .* was found$/ });
    expect([...sources.querySelectorAll(".ap-source__label")].map((c) => c.textContent)).toEqual([
      "Sidecar .txt",
      "File name",
    ]);
  });

  it("lists new names with their kind and site", async () => {
    const app = await started(0);
    app.fake.review.groups.set("unresolved", [
      reviewGroup("unresolved", "neko", {
        name: "neko",
        type: "character",
        files: 2,
        site: "pixiv",
        siteName: "Pixiv",
      }),
      reviewGroup("unresolved", "inu", { name: "inu", files: 1 }),
    ]);
    app.fake.review.files.set("unresolved:neko", reviewFiles([7, 8]));
    app.fake.review.files.set("unresolved:inu", reviewFiles([9]));
    app.review.recount();
    fireEvent.click(await screen.findByRole("button", { name: /To review/ }));
    await app.review.setKind("unresolved");
    await screen.findByText("Name as found");
    expect(screen.getByText("Pixiv")).toBeTruthy();
    expect(screen.getByText("Not known")).toBeTruthy();
  });

  it("shows no sidebar row while nothing waits, and the empty state in the tab", async () => {
    const { tabs } = await started(0);
    expect(screen.queryByRole("button", { name: /To review/ })).toBeNull();
    tabs.openReview();
    await screen.findByText("Nothing to review");
  });

  it("says only what is beside and inside the files suggests tags while no tagging model is chosen, with Open Models (board 162)", async () => {
    const { tabs } = await started(0);
    await (await import("../models")).load();
    tabs.openReview();
    expect(
      await screen.findByText(/^No tagging model is chosen yet: only what is beside and inside the files/),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Open Models" }));
    const set = await import("../settings");
    await vi.waitFor(() => expect(set.section.value).toBe("models"));
  });

  it("says over the waiting groups that no tagging model is in use, with Open Models (board 171)", async () => {
    const { tabs } = await started(3);
    await (await import("../models")).load();
    tabs.openReview();
    expect(await screen.findByText(/^No tagging model: suggestions come only from the files/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Open Models" })).toBeTruthy();
  });

  it("names every source of suggestions when a tagging model is chosen (board 162)", async () => {
    const { tabs, fake } = await started(0);
    const tagger = modelOf({ id: "wd", name: "WD", roles: ["tagger:image"], state: "ready" });
    fake.models.state = modelsStateOf([{ ...tagger, active: ["tagger:image"] }]);
    await (await import("../models")).load();
    tabs.openReview();
    expect(
      await screen.findByText(/^Tags are suggested by the tagging and image models, your tags with a description/),
    ).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Open Models" })).toBeNull();
  });
});

describe("the look-only viewer over the review (board 57)", () => {
  /** The screen with the viewer drawn too, on a group of five. */
  async function withViewer() {
    const app = await started(5);
    const { Viewer } = await import("./Viewer");
    render(<Viewer />);
    await open(5);
    const v = await import("../viewer");
    return { ...app, v };
  }

  it("opens on Enter over the group's files, names Review and says it is look only", async () => {
    const { v } = await withViewer();
    fireEvent.keyDown(window, { key: "Enter" });
    await screen.findByText("Look only");
    expect(v.looking()).toBe(true);
    expect(v.ids()).toEqual(ids(1000, 5));
    expect(screen.getByRole("button", { name: "Review" })).toBeTruthy();
    expect(screen.getByText("1 of 5 in portrait")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Open in its folder" })).toBeTruthy();
    expect(screen.queryByText("Note")).toBeNull();
    expect(screen.getByRole("heading", { name: "In Review: portrait" })).toBeTruthy();
  });

  it("ticks with Space, steps the review's cursor, and Escape goes back to the group", async () => {
    const { review, v } = await withViewer();
    fireEvent.keyDown(window, { key: "Enter" });
    await screen.findByText("Look only");
    fireEvent.keyDown(window, { key: " " });
    expect(review.ticked.value.has(1000)).toBe(false);
    expect(screen.getByRole("checkbox", { name: "Ticked in the group" })).toHaveProperty("checked", false);
    fireEvent.keyDown(window, { key: "ArrowRight" });
    expect(v.file()).toBe(1001);
    expect(review.cursor.value).toBe(1);
    fireEvent.keyDown(window, { key: "Escape" });
    expect(v.isOpen()).toBe(false);
    expect(review.cursor.value).toBe(1);
    expect(screen.getByRole("button", { name: "Confirm 4" })).toBeTruthy();
  });

  it("confirms the group's tag on the picture shown only with A, says so, and keeps the picture (board 181)", async () => {
    const { api, v } = await withViewer();
    fireEvent.keyDown(window, { key: "Enter" });
    await screen.findByText("Look only");
    const part = screen.getByRole("region", { name: "In Review: portrait" });
    expect(within(part).getByRole("button", { name: "Confirm" }).getAttribute("title")).toBe(
      "Confirm portrait on this picture (A)",
    );
    expect(within(part).getByText("Back to Review")).toBeTruthy();
    expect(screen.getAllByText("Back to Review")).toHaveLength(1); // each key once: the panel's own keys stay out
    fireEvent.keyDown(window, { key: "ArrowRight" });
    fireEvent.keyDown(window, { key: "a" });
    await vi.waitFor(() => expect(api.confirmTag).toHaveBeenCalledWith([1001], 30));
    expect(await within(part).findByText("Confirmed")).toBeTruthy();
    expect(within(part).getByText(/Ctrl\+Z takes it back/)).toBeTruthy();
    expect(v.file()).toBe(1001);
    expect(within(part).queryByRole("button", { name: "Confirm" })).toBeNull();
    fireEvent.keyDown(window, { key: "a" }); // said already: nothing more
    expect(api.confirmTag).toHaveBeenCalledOnce();
  });

  it("rejects with R and its button, the picture turned by , and . only (board 181, UX review O2)", async () => {
    const { api, v } = await withViewer();
    fireEvent.keyDown(window, { key: "Enter" });
    await screen.findByText("Look only");
    fireEvent.keyDown(window, { key: "r" });
    await vi.waitFor(() => expect(api.rejectTag).toHaveBeenCalledWith([1000], 30));
    expect(await screen.findByText("Rejected")).toBeTruthy();
    expect(v.turn()).toBe(0);
    fireEvent.keyDown(window, { key: "ArrowRight" });
    fireEvent.click(screen.getByRole("button", { name: "Reject" }));
    await vi.waitFor(() => expect(api.rejectTag).toHaveBeenCalledWith([1001], 30));
    fireEvent.keyDown(window, { key: "," });
    expect(v.turn()).not.toBe(0);
  });

  it("opens on a double-click on a tile of the group", async () => {
    const { v } = await withViewer();
    const tiles = document.querySelectorAll(".review__tile .ap-tile");
    const third = tiles[2];
    if (!third) throw new Error("no third tile");
    fireEvent.dblClick(third);
    await screen.findByText("Look only");
    expect(v.file()).toBe(1002);
  });
});

describe("a conflict answered from the viewer (board 181)", () => {
  it("picks a candidate for the picture shown only with 1 and 2", async () => {
    const app = await startedApp(async (api) => {
      await api.addNewTag([], "character:hatsune miku");
      await api.addNewTag([], "character:kagamine rin");
    });
    const tags = await app.api.tags();
    const miku = tags.find((x) => x.name === "hatsune miku")?.id ?? 0;
    const rin = tags.find((x) => x.name === "kagamine rin")?.id ?? 0;
    app.fake.review.groups.set("conflict", [reviewGroup("conflict", "c1", { tags: [miku, rin], files: 3 })]);
    app.fake.review.files.set("conflict:c1", reviewFiles(ids(2000, 3)));
    await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
    const review = await import("../review");
    const tabs = await import("../tabs");
    tabs.start(app.boot.info.value);
    review.listen();
    await (await import("../tagging")).readVocabulary();
    const { Review } = await import("./Review");
    const { Viewer } = await import("./Viewer");
    render(
      <>
        <Review />
        <Viewer />
      </>,
    );
    review.openOn("conflict", "c1");
    tabs.openReview();
    await vi.waitFor(() => expect(review.fileIds()).toEqual(ids(2000, 3)));
    const { lookInReview } = await import("../looks");
    lookInReview(2001);
    await screen.findByText("Look only");
    const part = screen.getByRole("region", { name: /^In Review: / });
    expect(within(part).getByRole("button", { name: "It is hatsune miku" })).toBeTruthy();
    await vi.waitFor(() => expect(document.activeElement?.closest(".viewer")).not.toBeNull()); // the viewer has the keys
    fireEvent.keyDown(window, { key: "2", code: "Digit2" });
    await vi.waitFor(() => expect(app.api.pickTag).toHaveBeenCalledWith([2001], "c1", rin));
    expect(await within(part).findByText("Confirmed")).toBeTruthy();
    expect(within(part).getByText("kagamine rin")).toBeTruthy();
  });
});
