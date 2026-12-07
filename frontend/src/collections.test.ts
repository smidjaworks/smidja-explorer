import { describe, expect, it, vi } from "vitest";
import type { Collection } from "./api";
import * as coll from "./collections";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const collection = (id: number, name: string, builtin = ""): Collection => ({
  id,
  name,
  builtin,
  files: 0,
  missing: 0,
});

/** The app started with the collections read: Pictures (101 to 103) open. */
async function started() {
  const app = await startedApp();
  const c = await import("./collections");
  const notice = await import("./notice");
  c.listen();
  await vi.waitFor(() => expect(c.list.value.length).toBe(1));
  return { ...app, c, notice };
}

describe("the pure parts", () => {
  const fav = collection(1, "Favourites", "favourites");
  const coat = collection(2, "Coat project");
  const armor = collection(3, "Armor sheets");
  const hands = collection(4, "Hands, warm light");

  it("lists the last two used first, then every other in its order (board 41)", () => {
    const all = [fav, coat, armor, hands];
    expect(coll.pickOrder(all, [4, 2, 3]).map((c) => c.id)).toEqual([4, 2, 1, 3]);
    expect(coll.pickOrder(all, []).map((c) => c.id)).toEqual([1, 2, 3, 4]);
    expect(coll.pickOrder(all, [9, 3]).map((c) => c.id)).toEqual([3, 1, 2, 4]); // one deleted since
    expect(coll.used([2, 3], 3)).toEqual([3, 2]);
  });

  it("takes all out with S only when every file is in, and puts them in otherwise", () => {
    const held = new Set([1, 2]);
    expect(coll.allFavourite([1, 2], held)).toBe(true);
    expect(coll.allFavourite([1, 3], held)).toBe(false);
    expect(coll.allFavourite([], held)).toBe(false);
    expect([...coll.withFavourites(held, [3], true)]).toEqual([1, 2, 3]);
    expect([...coll.withFavourites(held, [1], false)]).toEqual([2]);
  });

  it("counts a drop line in the order the moved files leave behind", () => {
    const order = [10, 11, 12, 13, 14];
    expect(coll.reorderTo(order, [11], 4)).toBe(3); // before 14: 10, 12, 13 stay before it
    expect(coll.reorderTo(order, [13, 14], 0)).toBe(0);
    expect(coll.reorderTo(order, [10], 5)).toBe(4); // the end
  });

  it("knows Favourites by its built-in name", () => {
    expect(coll.isFavourites(fav)).toBe(true);
    expect(coll.isFavourites(coat)).toBe(false);
    expect(coll.favouritesOf([coat, fav])).toBe(fav);
  });
});

describe("favourites", () => {
  it("fills the hearts at once with S, says so, and takes them out with S again", async () => {
    const { c, api, notice } = await started();
    await c.toggleFavourite([101, 102]);
    expect(api.toggleFavourites).toHaveBeenCalledWith([101, 102]);
    expect([...c.favourites.value].sort()).toEqual([101, 102]);
    expect(notice.notice.value).toEqual({ kind: "added", name: "", favourites: true, added: 2, already: 0 });
    await c.toggleFavourite([101, 102]);
    expect(c.favourites.value.size).toBe(0);
    await vi.waitFor(() => expect(c.list.value[0]?.files).toBe(0));
  });

  it("puts all in when only some were in", async () => {
    const { c } = await started();
    await c.toggleFavourite([101]);
    await c.toggleFavourite([101, 103]);
    expect([...c.favourites.value].sort()).toEqual([101, 103]);
  });

  it("gives the hearts back when Go refuses", async () => {
    const { c, fake } = await started();
    fake.refuse("failed");
    await c.toggleFavourite([101]);
    expect(c.favourites.value.size).toBe(0);
  });
});

describe("collections", () => {
  it("makes one with its files, refusing a name another has, under the field", async () => {
    const { c, api } = await started();
    c.askNew([101, 102]);
    c.typeName("Coat project");
    await c.make();
    expect(c.making.value).toBeNull();
    expect(api.createCollection).toHaveBeenCalledWith("Coat project", [101, 102]);
    await vi.waitFor(() => expect(c.list.value.map((x) => x.name)).toEqual(["Favourites", "Coat project"]));
    c.askNew([]);
    c.typeName("coat project");
    await c.make();
    expect(c.making.value?.refused).toBe("A collection called coat project exists");
    c.typeName("Coats");
    expect(c.making.value?.refused).toBe("");
  });

  it("adds to the end, counting the files that were in already, and lists it first next time", async () => {
    const { c, notice } = await started();
    c.askNew([101]);
    c.typeName("Coat project");
    await c.make();
    await vi.waitFor(() => expect(c.list.value.length).toBe(2));
    const id = c.list.value[1]?.id ?? 0;
    await c.addTo(id, [101, 102, 103]);
    expect(notice.notice.value).toEqual({
      kind: "added",
      name: "Coat project",
      favourites: false,
      added: 2,
      already: 1,
    });
    expect(c.recent.value[0]).toBe(id);
  });

  it("removes, renames, moves and deletes, never a file; Favourites stays first", async () => {
    const { c, api } = await started();
    for (const name of ["A", "B"]) {
      c.askNew([101]);
      c.typeName(name);
      await c.make();
    }
    await vi.waitFor(() => expect(c.list.value.length).toBe(3));
    const [, a, b] = c.list.value;
    await c.removeFrom(a?.id ?? 0, [101]);
    expect(api.removeFromCollection).toHaveBeenCalledWith(a?.id, [101]);
    c.renaming.value = b?.id ?? 0;
    await c.rename(b?.id ?? 0, "  Bee ");
    expect(api.renameCollection).toHaveBeenCalledWith(b?.id, "Bee");
    await c.rename(b?.id ?? 0, "Bee again"); // the field's focusout after Enter
    expect(api.renameCollection).toHaveBeenCalledTimes(1);
    await c.moveBy(b?.id ?? 0, -1);
    await vi.waitFor(() => expect(c.list.value.map((x) => x.name)).toEqual(["Favourites", "Bee", "A"]));
    await c.moveBy(b?.id ?? 0, -1); // not above Favourites
    expect(api.moveCollection).toHaveBeenCalledTimes(1);
    await c.remove(a?.id ?? 0);
    await vi.waitFor(() => expect(c.list.value.map((x) => x.name)).toEqual(["Favourites", "Bee"]));
    expect(api.deleteFiles).not.toHaveBeenCalled();
  });

  it("lists a collection in your order over the open folder, and Delete there removes from it", async () => {
    const { c, s, api } = await started();
    const sorting = await import("./sorting");
    c.askNew([103, 101, 201]);
    c.typeName("Mixed");
    await c.make();
    await vi.waitFor(() => expect(c.list.value.length).toBe(2));
    const id = c.list.value[1]?.id ?? 0;
    s.showCollection(id);
    await vi.waitFor(() => expect(s.ids.value).toEqual([103, 101, 201]));
    expect(sorting.yourOrder()).toBe(true);
    const act = await import("./actions");
    act.click(0, { ctrlKey: false, shiftKey: false });
    act.askDelete();
    await vi.waitFor(() => expect(api.removeFromCollection).toHaveBeenCalledWith(id, [103]));
    await vi.waitFor(() => expect(s.ids.value).toEqual([101, 201]));
  });

  it("reorders by a drop line, and moves to the start and the end", async () => {
    const { c, s, api } = await started();
    c.askNew([101, 102, 103]);
    c.typeName("Order");
    await c.make();
    await vi.waitFor(() => expect(c.list.value.length).toBe(2));
    const id = c.list.value[1]?.id ?? 0;
    s.showCollection(id);
    await vi.waitFor(() => expect(s.ids.value).toEqual([101, 102, 103]));
    await c.reorder(id, [101], c.reorderTo(s.ids.value, [101], 3));
    await vi.waitFor(() => expect(s.ids.value).toEqual([102, 103, 101]));
    const act = await import("./actions");
    act.click(2, { ctrlKey: false, shiftKey: false });
    act.moveInCollection("start");
    await vi.waitFor(() => expect(api.reorderCollection).toHaveBeenLastCalledWith(id, [101], 0));
    await vi.waitFor(() => expect(s.ids.value).toEqual([101, 102, 103]));
  });

  it("reads the collections a file is in, again when they change", async () => {
    const { c } = await started();
    await c.toggleFavourite([101]);
    await c.readMembership(101);
    expect(c.membership.value).toEqual({ file: 101, ids: [1] });
    await c.removeFrom(1, [101]);
    await vi.waitFor(() => expect(c.membership.value).toEqual({ file: 101, ids: [] }));
  });
});
