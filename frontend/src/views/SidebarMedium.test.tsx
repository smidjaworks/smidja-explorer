// The Medium section and badge as drawn (board 58), over a fake API: the
// groups with their counts and the art tags one level in, a click that
// puts a chip in the search field, Ctrl and a click that adds a second,
// the note while nothing has a medium, the badge on a tile, and files
// dropped on a medium (board 104).

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The app with Pictures (4) a library folder, its files sketch (102) and photo (103) confirmed, and the counts Go would give. */
async function drawn(counted = true) {
  const app = await startedApp(async (api) => {
    const controls = (await import("../test/fakeApi")).controlsOf(api);
    controls.libraryFolder(4);
    await api.addNewTag([102], "medium:sketch");
    await api.addNewTag([103], "medium:photo");
  });
  const tagging = await import("../tagging");
  await tagging.readVocabulary();
  const sketch = tagging.vocabulary.value.find((x) => x.name === "sketch")?.id ?? 0;
  const photo = tagging.vocabulary.value.find((x) => x.name === "photo")?.id ?? 0;
  const n = counted ? 1 : 0;
  vi.mocked(app.api.mediaInView).mockResolvedValue([
    { key: "photo", count: n, tags: [{ tag: photo, count: n }] },
    { key: "art", count: n, tags: [{ tag: sketch, count: n }] },
    { key: "ai", count: 0, tags: [] },
    { key: "screenshot", count: 0, tags: [] },
    { key: "video", count: 2, tags: [] },
  ]);
  const medium = await import("../medium");
  medium.start();
  const { App } = await import("./App");
  render(<App />);
  const section = within(await screen.findByRole("region", { name: "Medium" }));
  return { ...app, section, medium, tagging };
}

/** The rows of the section, as their text. */
const rows = (section: ReturnType<typeof within>): string[] =>
  section
    .getAllByRole("button")
    .filter((b: HTMLElement) => b.classList.contains("ap-row"))
    .map((b: HTMLElement) => b.textContent ?? "");

describe("the Medium section", () => {
  it("lists the groups with their counts, the art tags one level in and Video last (board 253)", async () => {
    const { section } = await drawn();
    await vi.waitFor(() =>
      expect(rows(section)).toEqual(["Photo1", "Art1", "sketch1", "AI-generated0", "Screenshot0", "Video2"]),
    );
    expect(section.queryByText("No file has a medium yet")).toBeNull();
  });

  it("filters on a group as a chip of the search field; Ctrl and a click adds a second; a click again takes it out", async () => {
    const { section, api } = await drawn();
    const filtering = await import("../filtering");
    const art = await section.findByRole("button", { name: /^Art/ });
    fireEvent.click(art);
    await vi.waitFor(() =>
      expect(filtering.filter.value.terms).toEqual([{ key: "medium", value: "art", negated: false }]),
    );
    await vi.waitFor(() =>
      expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ text: "medium:art" })),
    );
    expect(art.getAttribute("aria-pressed")).toBe("true");
    expect(screen.getByRole("button", { name: "Take Art out of the search" })).toBeTruthy();
    fireEvent.click(section.getByRole("button", { name: /^Photo/ }), { ctrlKey: true });
    await vi.waitFor(() => expect(filtering.filter.value.terms.map((t) => t.value)).toEqual(["art", "photo"]));
    fireEvent.click(section.getByRole("button", { name: /^Photo/ }));
    await vi.waitFor(() => expect(filtering.filter.value.terms.map((t) => t.value)).toEqual(["art"]));
  });

  it("says no file has a medium yet while every group is at 0, and folds", async () => {
    const { section } = await drawn(false);
    expect(await section.findByText("No file has a medium yet")).toBeTruthy();
    fireEvent.click(section.getByRole("button", { name: "Medium", expanded: true }));
    await vi.waitFor(() => expect(section.queryByText("No file has a medium yet")).toBeNull());
  });
});

describe("the medium badge", () => {
  it("is on a tile once the medium kind's tiles show it, named by its group", async () => {
    await drawn();
    const rows = await import("../rows");
    const show = await import("../tagdisplay");
    const { GridCell } = await import("./GridView");
    rows.need([102]);
    await vi.waitFor(() => expect(rows.row(102)?.tags?.length).toBe(1));
    const before = render(<GridCell item={102} selected={false} editing={false} />);
    expect(before.container.querySelector(".ap-tile__medium")).toBeNull();
    before.unmount();
    await show.setKind("medium", { tiles: "confirmed" });
    const after = render(<GridCell item={102} selected={false} editing={false} />);
    await vi.waitFor(() => expect(after.container.querySelector(".ap-medium")?.textContent).toBe("Art"));
    expect(after.container.querySelector(".ap-medium")?.getAttribute("title")).toBe("Art: sketch, confirmed");
    expect(after.container.querySelector(".tile-tags")).toBeNull();
  });
});

describe("files dropped on a medium (board 104)", () => {
  /** The element of a row that takes the drop: the row's own wrapper. */
  const placeOf = (row: HTMLElement): HTMLElement => {
    const place = row.parentElement;
    if (!place) throw new Error("no place");
    return place;
  };

  it("takes Explorer's files on Photo and on a kind of Art while the library has some; Art itself never", async () => {
    const { section, tagging } = await drawn();
    const tagdrop = await import("../tagdrop");
    const photo = placeOf(await section.findByRole("button", { name: /^Photo/ }));
    const sketch = placeOf(section.getByRole("button", { name: /^sketch/ }));
    const art = placeOf(section.getByRole("button", { name: /^Art/ }));
    expect(photo.hasAttribute("data-file-drop-target")).toBe(false);
    tagdrop.fromExplorer([102]);
    const id = (name: string): string => String(tagging.vocabulary.value.find((x) => x.name === name)?.id);
    await vi.waitFor(() => expect(photo.getAttribute("data-drop-tag")).toBe(id("photo")));
    expect(photo.getAttribute("data-drop-medium")).toBe("1");
    expect(sketch.getAttribute("data-drop-tag")).toBe(id("sketch"));
    expect(art.hasAttribute("data-file-drop-target")).toBe(false);
    tagdrop.fromExplorer(null);
    await vi.waitFor(() => expect(photo.hasAttribute("data-file-drop-target")).toBe(false));
  });

  it("leaves videos out of another medium, and takes nothing on Video (board 253)", async () => {
    const { section, api, fake } = await drawn();
    fake.videos.set(101, { ms: 8_000, undrawn: "" });
    const held = await import("../rows");
    held.reread([101]);
    held.need([101, 103]);
    await vi.waitFor(() => expect(held.row(101)?.kind).toBe("video"));
    const drag = await import("../dragging");
    const { tagLines } = await import("./DragHint");
    const photo = placeOf(await section.findByRole("button", { name: /^Photo/ }));
    const video = placeOf(section.getByRole("button", { name: /^Video/ }));
    const start = { dataTransfer: null, ctrlKey: false, shiftKey: false, clientX: 0, clientY: 0 };
    const says = (files: readonly number[], over: HTMLElement): string[] => {
      drag.end();
      drag.begin(
        { ...start, currentTarget: null, defaultPrevented: false, preventDefault: () => undefined },
        { files: [...files], dirs: [], from: 4 },
      );
      fireEvent.dragOver(over);
      const hint = drag.hint.value?.tag;
      return hint ? tagLines(hint) : [];
    };
    expect(says([101, 103], photo)).toEqual(["Mark 1 of 2 files as Photo", "1 is a video and is left as it is"]);
    expect(says([101], photo)).toEqual(["This file is a video", "A video takes no other medium"]);
    fireEvent.drop(photo);
    expect(says([103], video)).toEqual(["Video is for video files", "The file itself says which it is"]);
    fireEvent.drop(video);
    expect(api.setMedium).not.toHaveBeenCalled();
  });

  it("marks the app's files dropped on Photo as photos, and outlines the row while over", async () => {
    const { section, api, tagging } = await drawn();
    const drag = await import("../dragging");
    const photo = placeOf(await section.findByRole("button", { name: /^Photo/ }));
    const start = { dataTransfer: null, ctrlKey: false, shiftKey: false, clientX: 0, clientY: 0 };
    drag.begin(
      { ...start, currentTarget: null, defaultPrevented: false, preventDefault: () => undefined },
      { files: [101], dirs: [], from: 4 },
    );
    fireEvent.dragOver(photo);
    await vi.waitFor(() => expect(photo.classList.contains("is-over")).toBe(true));
    expect(drag.hint.value?.tag).toMatchObject({ name: "Photo", medium: true, count: 1 });
    fireEvent.drop(photo);
    const id = tagging.vocabulary.value.find((x) => x.name === "photo")?.id;
    await vi.waitFor(() => expect(api.setMedium).toHaveBeenCalledWith([101], id));
    await vi.waitFor(() => expect(photo.classList.contains("is-over")).toBe(false));
  });
});
