// The suggestions in the viewer's panel (board 39), drawn over a fake API
// with Art open: the files 260 down to 201, file 260 shown.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { Candidate, EntryKind, ReviewEntry, Tag } from "../api";
import { freshApi } from "../test/app";
import { reviewFiles, reviewGroup } from "../test/fakeReview";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const tag = (id: number, name: string, type = "general"): Tag => ({
  id,
  name,
  type,
  series: [],
  characters: 0,
  otherNames: [],
  count: 0,
  suggested: 0,
  aliases: [],
  description: "",
  media: "any",
  byFace: false,
  foundByFace: 0,
  builtin: "",
  links: [],
});

/** An entry as Go sends it, from a sidecar. */
function entry(kind: EntryKind, key: string, tags: readonly number[], score = 0.9, more: Partial<ReviewEntry> = {}) {
  const candidates: Candidate[] = tags.map((t) => ({
    tag: t,
    score,
    evidence: [{ producer: "sidecar", format: "txt", from: "tag", text: `t${t}`, score }],
  }));
  return { kind, key, item: 0, type: "general", name: "", score, candidates, disagreed: [], ...more };
}

const miku = entry("suggested", ",10,", [10], 0.9, { type: "character" });
const hair = entry("suggested", ",11,", [11], 0.8);
const twin = entry("unsure", ",12,", [12], 0.5);
const artist = entry("conflict", ",20,21,", [20, 21], 0.8, { type: "artist" });
const newName = entry("unresolved", "x", [0], 0.85, { type: "artist", name: "x" });
const ignored = entry("ignored", "highres", [0], 0, { name: "highres" });

/** The viewer drawn on file 260 of Art, in the library or not, with these entries on it. */
async function drawn(entries: readonly ReviewEntry[], library = true, due = false) {
  const { api, fake } = await freshApi();
  if (library) fake.libraryFolder(5);
  fake.review.onFile.set(260, { file: 260, entries, due });
  const tagging = await import("../tagging");
  tagging.vocabulary.value = [
    tag(10, "hatsune miku", "character"),
    tag(11, "long hair"),
    tag(12, "twintails"),
    tag(20, "some-artist", "artist"),
    tag(21, "painter", "artist"),
  ];
  const s = await import("../state");
  const v = await import("../viewer");
  const tabs = await import("../tabs");
  const review = await import("../review");
  const { Viewer } = await import("./Viewer");
  await s.openDir(5);
  v.open(260);
  render(<Viewer />);
  await screen.findByText("file_260.png", { selector: ".viewer__name" });
  return { api, fake, v, tabs, review };
}

const press = (key: string, target: Element | Window = window): boolean => fireEvent.keyDown(target, { key });

describe("ViewerSuggestions", () => {
  layoutEachTest();

  it("draws the parts in the board's order, each only when it has something", async () => {
    await drawn([ignored, newName, artist, twin, hair, miku]);
    await screen.findByRole("button", { name: 'Confirm "hatsune miku"' });
    const labels = [
      ...document.querySelectorAll(".viewer__info .viewer__suggest .ap-heading--l3 .ap-heading__title"),
    ].map((e) => e.textContent);
    expect(labels).toEqual(["Suggested", "Not sure", "Why", "Conflict", "New names", "Ignored (1)"]);
    expect(screen.getByRole("button", { name: "Confirm all 2" })).toBeTruthy();
    expect(screen.getByText("Artist: some-artist or painter?")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Review this file" })).toBeTruthy();
    expect(screen.queryByText("highres")).toBeNull(); // Ignored is folded
    expect(document.querySelector(".is-muted .ap-chip__press")?.textContent).toBe("twintails50%");
  });

  it("confirms a chip on a click and rejects it with its cross, asking nothing", async () => {
    const { api } = await drawn([miku, hair]);
    fireEvent.click(await screen.findByRole("button", { name: 'Confirm "hatsune miku"' }));
    await vi.waitFor(() => expect(api.confirmTag).toHaveBeenCalledWith([260], 10));
    await vi.waitFor(() => expect(screen.queryByRole("button", { name: 'Confirm "hatsune miku"' })).toBeNull());
    fireEvent.click(screen.getByRole("button", { name: 'Reject "long hair"' }));
    await vi.waitFor(() => expect(api.rejectTag).toHaveBeenCalledWith([260], 11));
    expect(document.querySelector(".ap-dialog")).toBeNull();
  });

  it("rejects a focused chip with Backspace; Delete never rejects", async () => {
    const { api } = await drawn([miku]);
    const chip = await screen.findByRole("button", { name: 'Confirm "hatsune miku"' });
    chip.focus();
    press("Delete", chip);
    expect(api.rejectTag).not.toHaveBeenCalled();
    press("Backspace", chip);
    await vi.waitFor(() => expect(api.rejectTag).toHaveBeenCalledWith([260], 10));
  });

  it("confirms all suggested with the button and with A, in one call", async () => {
    const { api } = await drawn([miku, twin, hair]);
    fireEvent.click(await screen.findByRole("button", { name: "Confirm all 2" }));
    await vi.waitFor(() => expect(api.confirmFile).toHaveBeenCalledWith(260, [10, 11]));
    await vi.waitFor(() => expect(screen.queryByRole("button", { name: "Confirm all 2" })).toBeNull());
    expect(screen.getByRole("button", { name: 'Confirm "twintails"' })).toBeTruthy();
    press("a");
    expect(api.confirmFile).toHaveBeenCalledTimes(1); // only Not sure is left
  });

  it("opens Why, kept, with a row per item, and on a tag from the chip's menu", async () => {
    const { api } = await drawn([miku, hair]);
    fireEvent.click(await screen.findByTitle("Show why"));
    expect(api.savePanel).toHaveBeenLastCalledWith(expect.objectContaining({ why: true }));
    expect(screen.getAllByText("Sidecar .txt · 90%").length).toBeGreaterThan(0);
    fireEvent.contextMenu(screen.getByRole("button", { name: 'Confirm "long hair"' }));
    const menu = await screen.findByRole("menu", { name: "Suggested tag long hair" });
    const items = [...menu.querySelectorAll("button")].map((b) => b.textContent);
    expect(items[0]).toContain("Confirm");
    expect(items).toContain("Review this file");
    fireEvent.click(screen.getByRole("menuitem", { name: "Why" }));
    expect(await screen.findByText("Why long hair")).toBeTruthy();
    expect(screen.getByText("Together")).toBeTruthy();
  });

  it("follows each suggestion with its sources, and a source opens Why for its tag (board 60)", async () => {
    await drawn([miku, hair]);
    const sources = await screen.findByRole("group", { name: "Where long hair was found" });
    const chip = sources.querySelector(".ap-source");
    expect(chip?.textContent).toBe("Sidecar .txt80%");
    expect(chip?.getAttribute("title")).toBe("Sidecar .txt: t11 · 80%");
    if (!(chip instanceof HTMLElement)) throw new Error("no source chip");
    fireEvent.click(chip);
    expect(await screen.findByText("Why long hair")).toBeTruthy();
  });

  it("answers a conflict and a new name in place", async () => {
    const { api } = await drawn([artist, newName]);
    fireEvent.click(await screen.findByRole("button", { name: "It is some-artist" }));
    await vi.waitFor(() => expect(api.pickTag).toHaveBeenCalledWith([260], ",20,21,", 20));
    fireEvent.click(await screen.findByRole("button", { name: "Create the tag" }));
    await vi.waitFor(() => expect(api.createTags).toHaveBeenCalledWith([{ key: "x", name: "x", kind: "artist" }]));
  });

  it("opens the review tab on the file's first item with the file under the cursor", async () => {
    const { fake, tabs, review } = await drawn([newName, twin, miku]);
    fake.review.groups.set("suggested", [reviewGroup("suggested", ",10,", { tags: [10], files: 3 })]);
    fake.review.files.set("suggested:,10,", reviewFiles([1, 260, 3]));
    fireEvent.click(await screen.findByRole("button", { name: "Review this file" }));
    expect(tabs.reviewShown()).toBe(true);
    await vi.waitFor(() => expect(review.cursorFile()).toBe(260));
    expect(review.current()?.key).toBe(",10,");
  });

  it("hands Another name for… to the review tab on the name", async () => {
    const { fake, tabs, review } = await drawn([newName]);
    fake.review.groups.set("unresolved", [reviewGroup("unresolved", "x", { name: "x", files: 2 })]);
    fake.review.files.set("unresolved:x", reviewFiles([5, 260]));
    fireEvent.click(await screen.findByRole("button", { name: "Another name for…" }));
    expect(tabs.reviewShown()).toBe(true);
    await vi.waitFor(() => expect(review.cursorFile()).toBe(260));
    expect(review.kind.value).toBe("unresolved");
  });

  it("says in one line when nothing waits, when the file is not read yet, and outside the library", async () => {
    await drawn([]);
    expect(await screen.findByText("Nothing waits on this file.")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Review this file" })).toBeNull();
  });

  it("says not read yet while the merge has the file to read", async () => {
    await drawn([], true, true);
    expect(await screen.findByText("Tags are suggested once the background work has read this file.")).toBeTruthy();
  });

  it("says tags are suggested only in the library outside it, and reads nothing", async () => {
    const { api } = await drawn([miku], false);
    expect(await screen.findByText("Tags are suggested only for files in the library folders.")).toBeTruthy();
    expect(api.fileReview).not.toHaveBeenCalled();
    expect(screen.queryByRole("button", { name: 'Confirm "hatsune miku"' })).toBeNull();
  });
});
