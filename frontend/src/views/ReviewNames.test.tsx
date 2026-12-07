// The New name panel and Check again as drawn (board 4, ADR 0049): the kind
// line stated or guessed, "Create the tag" turned into "Another name for
// Shenhe (character)?" when the name is taken, the refusal across a stated
// kind and its "Create xyz as an artist", the sentence before the button of
// a guessed kind, the key kept and the series, the translated pair offered
// after an answer, and Keep or Take off on the ticked files.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { ReviewGroup } from "../api";
import { startedApp } from "../test/app";
import { reviewFiles, reviewGroup } from "../test/fakeReview";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

const xyz = reviewGroup("unresolved", "xyz", {
  name: "xyz",
  type: "artist",
  files: 34,
  kindSource: "stated",
  from: { producer: "sidecar", format: "json", from: "artist_field", text: "xyz" },
});

const guessed = reviewGroup("unresolved", "shenhe (genshin impact)", {
  name: "shenhe (genshin impact)",
  type: "character",
  files: 12,
  kindSource: "guessed",
  kindReason: "name_series",
  series: ["Genshin Impact"],
  pair: "申鶴",
});

/** The review tab, opened and drawn, on the kind given. */
async function reviewOn(app: Awaited<ReturnType<typeof startedApp>>, kind: "unresolved" | "recheck") {
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  const review = await import("../review");
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  review.listen();
  const { Review } = await import("./Review");
  render(<Review />);
  await review.recount();
  tabs.openReview();
  await review.setKind(kind);
  return review;
}

/** The review screen on New names, with Shenhe (character) in the vocabulary and the groups given. */
async function shown(list: readonly ReviewGroup[]) {
  const app = await startedApp(async (api) => {
    await api.addNewTag([], "character:Shenhe");
    await api.addNewTag([], "artist:Kuro");
  });
  app.fake.review.groups.set("unresolved", [...list]);
  for (const g of list) app.fake.review.files.set(`unresolved:${g.key}`, reviewFiles([7, 8]));
  const tagging = await import("../tagging");
  await tagging.readVocabulary();
  const review = await reviewOn(app, "unresolved");
  return { ...app, review };
}

/** Opens "Another name for…" and picks the line of the tag named. */
async function mapTo(typed: string, line: RegExp): Promise<void> {
  fireEvent.click(screen.getByRole("button", { name: "Another name for…" }));
  const field = await screen.findByRole("textbox", { name: "Another name for" });
  fireEvent.input(field, { target: { value: typed } });
  fireEvent.click(await screen.findByRole("menuitem", { name: line }));
}

describe("the new names' table", () => {
  it("is a Table: a click shows a name, Ctrl and a click picks another, the arrows choose", async () => {
    const { review } = await shown([xyz, guessed]);
    const table = await screen.findByRole("grid", { name: "New names" });
    const rowOf = (name: string): HTMLElement => {
      const found = within(table).getByText(name).closest<HTMLElement>("[role=row]");
      if (!found) throw new Error(`no row for ${name}`);
      return found;
    };
    fireEvent.click(rowOf("xyz"));
    await vi.waitFor(() => expect(review.chosen.value).toBe(xyz.key));
    fireEvent.click(rowOf("shenhe (genshin impact)"), { ctrlKey: true });
    await vi.waitFor(() => expect([...review.picked.value].sort()).toEqual([guessed.key, xyz.key].sort()));
    expect(rowOf("xyz").getAttribute("aria-selected")).toBe("true");
    expect(rowOf("shenhe (genshin impact)").getAttribute("aria-selected")).toBe("true");
    fireEvent.keyDown(rowOf("shenhe (genshin impact)"), { key: "ArrowUp" });
    await vi.waitFor(() => expect(review.chosen.value).toBe(xyz.key));
    expect(review.picked.value.size).toBe(0);
    expect(within(table).getAllByRole("columnheader")[4]?.className).toContain("is-end");
    fireEvent.click(rowOf("shenhe (genshin impact)"), { shiftKey: true });
    await vi.waitFor(() => expect([...review.picked.value].sort()).toEqual([guessed.key, xyz.key].sort()));
    expect(review.chosen.value).toBe(xyz.key);
    fireEvent.click(rowOf("xyz"));
    await vi.waitFor(() => expect(review.picked.value.size).toBe(0));
    fireEvent.keyDown(rowOf("xyz"), { key: "a", ctrlKey: true });
    await vi.waitFor(() => expect(review.picked.value.size).toBe(2));
    const create = await screen.findByRole("button", { name: "Create 2 tags as their kinds" });
    const clear = screen.getByRole("button", { name: "Clear" });
    expect(create.classList.contains("ap-btn--primary")).toBe(true);
    expect(clear.classList.contains("ap-btn--primary")).toBe(false);
    expect(create.compareDocumentPosition(clear) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });
});

describe("a new name", () => {
  it("says the kind a sidecar stated and where the name came from", async () => {
    await shown([xyz]);
    expect(await screen.findByText("Artist · stated")).toBeTruthy();
    expect(screen.getByText("— stated by the sidecar")).toBeTruthy();
    expect(screen.getByText("From the artist field of a .json sidecar.")).toBeTruthy();
    expect(screen.getByText("Its files show")).toBeTruthy();
  });

  it("refuses another name of a character for a stated artist, and offers to create it as an artist", async () => {
    const { api } = await shown([xyz]);
    await screen.findByText("Artist · stated");
    await mapTo("shen", /Shenhe/);
    expect(await screen.findByText("xyz is an artist, as its source says.")).toBeTruthy();
    expect(api.mapName).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Create xyz as an artist" }));
    await vi.waitFor(() =>
      expect(api.createTags).toHaveBeenCalledWith([
        { key: "xyz", name: "xyz", kind: "artist", keepKey: false, series: [] },
      ]),
    );
  });

  it("turns Create the tag into Another name for the tag that has the name, and makes nothing", async () => {
    const { api } = await shown([guessed]);
    const field = await screen.findByRole("textbox", { name: "Tag" });
    fireEvent.input(field, { target: { value: "Shenhe" } });
    expect(await screen.findByText("Shenhe (character) has this name.")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Create the tag" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Another name for Shenhe (character)?" }));
    await vi.waitFor(() => expect(api.mapName).toHaveBeenCalledWith("shenhe (genshin impact)", expect.any(Number)));
    expect(api.createTags).not.toHaveBeenCalled();
  });

  it("says why a kind is a guess, keeps the key when ticked and creates the character with its series", async () => {
    const { api } = await shown([guessed]);
    expect(await screen.findByText("— a guess: “genshin impact” in brackets is a series you have")).toBeTruthy();
    fireEvent.input(screen.getByRole("textbox", { name: "Tag" }), { target: { value: "Yae" } });
    const keep = screen.getByRole("checkbox", { name: "Keep “shenhe (genshin impact)” as another name" });
    expect(keep).toHaveProperty("checked", true);
    expect(screen.getByText("Genshin Impact", { selector: ".ap-chip, .ap-chip *" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Create the tag" }));
    await vi.waitFor(() => expect(api.createTags).toHaveBeenCalled());
    expect(api.addNewTag).toHaveBeenCalledWith([], "series:Genshin Impact");
    const [made] = api.createTags.mock.calls[0]?.[0] ?? [];
    expect(made).toMatchObject({ name: "Yae", kind: "character", keepKey: true });
    expect(made?.series).toHaveLength(1);
  });

  it("says what a guessed name becomes before the button, then offers the translated pair", async () => {
    const pair = reviewGroup("unresolved", "申鶴", { name: "申鶴", type: "character", files: 41 });
    const { api } = await shown([guessed, pair]);
    await screen.findByText("Character · a guess");
    await mapTo("shen", /Shenhe/);
    expect(await screen.findByText("shenhe (genshin impact) becomes another name of Shenhe (character).")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Make it another name" }));
    await screen.findByText("申鶴 came with it on 2 files.");
    fireEvent.click(screen.getByRole("button", { name: "Another name too" }));
    await vi.waitFor(() => expect(api.mapName).toHaveBeenLastCalledWith("申鶴", expect.any(Number)));
  });
});

describe("a new name for a tag no one has (board 49)", () => {
  it("offers a new tag of the name's kind last, which makes it and maps the name in one call", async () => {
    const { api } = await shown([guessed]);
    await screen.findByText("Character · a guess");
    fireEvent.click(screen.getByRole("button", { name: "Another name for…" }));
    const field = await screen.findByRole("textbox", { name: "Another name for" });
    fireEvent.input(field, { target: { value: "shenhe" } });
    await screen.findByRole("menuitem", { name: /Shenhe/ });
    expect(screen.queryByRole("menuitem", { name: /New character tag/ })).toBeNull();
    fireEvent.input(field, { target: { value: "  yae   miko " } });
    fireEvent.click(await screen.findByRole("menuitem", { name: /New character tag "yae miko"/ }));
    await vi.waitFor(() =>
      expect(api.mapToNewTag).toHaveBeenCalledWith("shenhe (genshin impact)", "character", "yae miko"),
    );
    expect(api.mapName).not.toHaveBeenCalled();
  });

  it("says when to use which, and keeps the help open as the owner left it", async () => {
    const { api } = await shown([guessed]);
    await screen.findByText("Character · a guess");
    expect(screen.getByText(/Another name for… when it is a spelling of a tag you have/)).toBeTruthy();
    expect(screen.queryByText(/No files move/)).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Merge or other name?" }));
    expect(await screen.findByText(/No files move/)).toBeTruthy();
    await vi.waitFor(() =>
      expect(api.savePanel).toHaveBeenLastCalledWith(expect.objectContaining({ mergeHelp: true })),
    );
  });
});

describe("Check again", () => {
  it("ticks nothing first, and takes the tag off the ticked files", async () => {
    const app = await startedApp();
    app.fake.review.groups.set("recheck", [
      reviewGroup("recheck", ",30,", { tags: [30], name: "xyz", type: "character", files: 2 }),
    ]);
    app.fake.review.files.set("recheck:,30,", reviewFiles([7, 8]));
    const review = await reviewOn(app, "recheck");
    const keep = await screen.findByRole("button", { name: "Keep on 0 ticked" });
    expect(keep).toHaveProperty("disabled", true);
    review.toggleTick(8);
    fireEvent.click(await screen.findByRole("button", { name: "Take off 1 ticked" }));
    await vi.waitFor(() => expect(app.api.recheck).toHaveBeenCalledWith([8], 30, false));
  });
});
