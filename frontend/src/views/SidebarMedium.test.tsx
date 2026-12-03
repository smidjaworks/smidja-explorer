// The Medium section and badge as drawn (board 58), over a fake API: the
// groups with their counts and the art tags one level in, a click that
// puts a chip in the search field, Ctrl and a click that adds a second,
// the note while nothing has a medium, and the badge on a tile.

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
  it("lists the four groups with their counts, the art tags one level in", async () => {
    const { section } = await drawn();
    await vi.waitFor(() =>
      expect(rows(section)).toEqual(["Photo1", "Art1", "sketch1", "AI-generated0", "Screenshot0"]),
    );
    expect(section.queryByText("No file has a medium yet")).toBeNull();
  });

  it("filters on a group as a chip of the search field; Ctrl and a click adds a second; a click again takes it out", async () => {
    const { section, s, api } = await drawn();
    const art = await section.findByRole("button", { name: /^Art/ });
    fireEvent.click(art);
    await vi.waitFor(() => expect(s.filter.value.terms).toEqual([{ key: "medium", value: "art", negated: false }]));
    await vi.waitFor(() =>
      expect(api.filesIn).toHaveBeenLastCalledWith(4, expect.objectContaining({ text: "medium:art" })),
    );
    expect(art.getAttribute("aria-pressed")).toBe("true");
    expect(screen.getByRole("button", { name: "Take Art out of the search" })).toBeTruthy();
    fireEvent.click(section.getByRole("button", { name: /^Photo/ }), { ctrlKey: true });
    await vi.waitFor(() => expect(s.filter.value.terms.map((t) => t.value)).toEqual(["art", "photo"]));
    fireEvent.click(section.getByRole("button", { name: /^Photo/ }));
    await vi.waitFor(() => expect(s.filter.value.terms.map((t) => t.value)).toEqual(["art"]));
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
    const { s } = await drawn();
    const show = await import("../tagdisplay");
    const { GridCell } = await import("./GridView");
    s.need([102]);
    await vi.waitFor(() => expect(s.row(102)?.tags?.length).toBe(1));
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
