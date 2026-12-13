// The tag manager's tag identity as drawn (boards 32 and 38, ADR 0049), over
// a fake API: an other name's chip with its origin, mark and menu; "This is
// a different tag…" and its dialog, with Undo in the toast; the refusals of
// "Add a name" and "Add it anyway"; Other names to look at; a character's
// series as chips; the relations and the files a row opens; the merge
// target of one kind.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { TagKind } from "../api";
import { rejection } from "../test/fakeApi";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const type = (field: HTMLElement, text: string): boolean => fireEvent.input(field, { target: { value: text } });

/** Shenhe (character) with the other name xyz, to check; Genshin Impact, Kuro the artist; the manager open and drawn. */
async function opened() {
  const app = await startedApp(async (api) => {
    await api.addNewTag([101, 102], "character:Shenhe");
    await api.addNewTag([], "series:Genshin Impact");
    await api.addNewTag([101], "artist:Kuro");
  });
  const { api, fake } = app;
  const tags = await api.tags();
  const id = (name: string): number => tags.find((x) => x.name === name)?.id ?? 0;
  const shenhe = id("Shenhe");
  await api.addTagAlias(shenhe, "xyz");
  fake.identity.checks = [{ text: "xyz", tag: shenhe, reason: "stated_kind", kind: "artist", count: 9, other: 0 }];
  fake.identity.relations.set(shenhe, [
    { relation: "drawn_by", kind: "artist", tags: [{ tag: id("Kuro"), files: 1 }], more: 0 },
  ]);
  const split = api.splitAlias.getMockImplementation();
  api.splitAlias.mockImplementation(async (tag: number, alias: string, kind: TagKind, name: string) => {
    if (!split) throw new Error("no fake");
    const made = await split(tag, alias, kind, name);
    fake.made({ action: "tag.split", args: { tag: "Shenhe", alias } });
    return made;
  });
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  const tabs = await import("../tabs");
  const undo = await import("../undo");
  tabs.start(app.boot.info.value);
  undo.listen();
  await (await import("../tagging")).readVocabulary();
  const tm = await import("../tagmanager");
  const { TagManager } = await import("./TagManager");
  const { Notice } = await import("./Notice");
  tabs.openTags();
  render(
    <>
      <TagManager />
      <Notice />
    </>,
  );
  await screen.findByRole("grid");
  tm.choose(shenhe);
  await screen.findByRole("textbox", { name: "Name" });
  return { ...app, tabs, tm, shenhe, kuro: id("Kuro"), genshin: id("Genshin Impact") };
}

describe("an other name in the tag manager", () => {
  it("shows its origin, marks it when it is to check, and splits it off with Undo in the toast", async () => {
    const { api, shenhe } = await opened();
    const menu = await screen.findByRole("button", { name: "More for xyz" });
    const chip = menu.closest(".ap-chip");
    expect(chip?.getAttribute("title")).toBe("Typed in the tag manager");
    expect(chip?.className).toContain("has-warning");
    fireEvent.click(menu);
    fireEvent.click(await screen.findByRole("menuitem", { name: "This is a different tag…" }));
    const dialog = await screen.findByRole("dialog");
    expect(within(dialog).getByText("Make “xyz” a separate tag")).toBeTruthy();
    expect(within(dialog).getByRole("button", { name: /Artist/ })).toBeTruthy();
    expect(within(dialog).getByText("The sources name it as an artist on 9 files.")).toBeTruthy();
    fireEvent.click(within(dialog).getByRole("button", { name: "Make it a separate tag" }));
    await vi.waitFor(() => expect(api.splitAlias).toHaveBeenCalledWith(shenhe, "xyz", "artist", "xyz"));
    expect(
      await screen.findByText("Made “xyz” a tag of its own, apart from “Shenhe”".replace(/[“”]/g, '"')),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Undo" })).toBeTruthy();
  });

  it("refuses a name of a tag of another kind, and adds a name the sources state only when asked", async () => {
    const { api } = await opened();
    const field = screen.getByRole("textbox", { name: "Add a name" });
    api.addTagAlias.mockRejectedValueOnce(
      rejection("invalid", "alias_is_tag", { alias: "kuro", tag: "3", name: "Kuro", kind: "artist" }),
    );
    type(field, "Kuro");
    fireEvent.submit(field);
    expect(await screen.findByText("That is the name of the artist Kuro.")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Add it anyway" })).toBeNull();
    api.addTagAlias.mockRejectedValueOnce(
      rejection("invalid", "alias_kind_stated", { alias: "def", kind: "artist", count: "9" }),
    );
    type(field, "def");
    fireEvent.submit(field);
    expect(await screen.findByText("Named as an artist on 9 files.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Add it anyway" }));
    await vi.waitFor(() => expect(api.addTagAlias).toHaveBeenLastCalledWith(expect.any(Number), "def", true));
  });

  it("lists Other names to look at and keeps one with It is the same", async () => {
    const { api, shenhe } = await opened();
    fireEvent.click(screen.getByRole("button", { name: /Other names to look at/ }));
    expect(await screen.findByText("Named as an artist on 9 files")).toBeTruthy();
    expect(screen.getByText("Shenhe · character")).toBeTruthy();
    const table = screen.getByRole("grid", { name: "Other names to look at" });
    const heads = within(table).getAllByRole("columnheader");
    expect(heads.map((h) => h.textContent)).toEqual(["Other name", "Of the tag", "Why"]);
    const row = within(table).getAllByRole("row")[1];
    expect(row?.getAttribute("aria-selected")).toBe("true");
    expect(row?.tabIndex).toBe(0);
    fireEvent.click(screen.getByRole("button", { name: "It is the same" }));
    await vi.waitFor(() => expect(api.keepAlias).toHaveBeenCalledWith(shenhe, "xyz"));
    expect(await screen.findByText("No other names to look at")).toBeTruthy();
    expect(
      within(screen.getByRole("grid", { name: "Other names to look at" })).getAllByRole("columnheader"),
    ).toHaveLength(3);
  });

  it("puts a character in a series by chip, lists who drew it, and opens the files with both", async () => {
    const { api, shenhe, kuro, genshin } = await opened();
    const filtering = await import("../filtering");
    expect(screen.getByText("No series")).toBeTruthy();
    fireEvent.click(within(screen.getByRole("region", { name: "Series" })).getByRole("button", { name: "Series" }));
    fireEvent.click(await screen.findByRole("button", { name: "Add a series" }));
    type(await screen.findByRole("textbox", { name: "A series" }), "gen");
    fireEvent.click(await screen.findByRole("menuitem", { name: /Genshin Impact/ }));
    await vi.waitFor(() => expect(api.setTagSeries).toHaveBeenCalledWith(shenhe, [genshin]));
    expect(await screen.findByText("Drawn by")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /Kuro/ }));
    await vi.waitFor(() => expect(filtering.filter.value.tags).toEqual([shenhe, kuro]));
  });

  it("offers only tags of the same kind to merge into", async () => {
    await opened();
    fireEvent.click(screen.getByRole("button", { name: "Merge into another tag" }));
    const field = await screen.findByRole("textbox", { name: "The tag to merge into" });
    type(field, "k");
    expect(screen.queryByRole("menuitem", { name: /Kuro/ })).toBeNull();
    type(field, "s");
    expect(screen.queryByRole("menuitem", { name: /Genshin/ })).toBeNull();
  });
});
