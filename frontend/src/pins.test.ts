import { describe, expect, it, vi } from "vitest";
import type { Location, Pin } from "./api";
import * as pins from "./pins";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const pin = (over: Partial<Pin>): Pin => ({
  id: 1,
  kind: "dir",
  dir: 5,
  file: 0,
  path: "C:\\Users\\me\\Pictures\\Art",
  name: "Art",
  label: "",
  icon: "folder",
  tint: "ink",
  away: "",
  ...over,
});

const press = (key: string, held: { ctrlKey?: boolean; shiftKey?: boolean; altKey?: boolean } = {}) => ({
  key,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  ...held,
});

describe("what a pin shows", () => {
  it("takes its own name, icon and tint, and falls back to its target's name and its kind's icon in ink", () => {
    expect(pins.labelOf(pin({ label: "Poses" }))).toBe("Poses");
    expect(pins.labelOf(pin({}))).toBe("Art");
    expect(pins.iconOf(pin({ icon: "star" }))).toBe("star");
    expect(pins.iconOf(pin({ icon: "rocket" }))).toBe("folder");
    expect(pins.iconOf(pin({ kind: "file", icon: "" }))).toBe("image");
    expect(pins.tintOf(pin({ tint: "warm" }))).toBe("warm");
    expect(pins.tintOf(pin({ tint: "red" }))).toBe("ink");
  });

  it("is of the open folder by its row, or by its path when it has none", () => {
    const dir = {
      canBeLibrary: true,
      excluded: false,
      id: 5,
      parent: 4,
      name: "Art",
      path: "C:\\USERS\\me\\Pictures\\Art",
      hasChildren: true,
      library: false,
      denied: false,
      modifiedMs: 0,
      unreachable: "",
      files: 0,
      counted: false,
    };
    const here: Location = { dir, crumbs: [], dirs: [], order: [], shows: "", mayAdd: false };
    expect(pins.isHere(pin({}), here)).toBe(true);
    expect(pins.isHere(pin({ dir: 0 }), here)).toBe(true);
    expect(pins.isHere(pin({ dir: 6 }), here)).toBe(false);
    expect(pins.isHere(pin({ kind: "file", dir: 5 }), here)).toBe(false);
    expect(pins.isHere(pin({}), null)).toBe(false);
  });

  it("names a folder by the last part of its path, and a drive by its path", () => {
    expect(pins.baseName("C:\\Users\\me")).toBe("me");
    expect(pins.baseName("C:\\")).toBe("C:\\");
  });
});

describe("Ctrl+D", () => {
  const pinned = [pin({ id: 1, dir: 5 }), pin({ id: 2, kind: "file", dir: 5, file: 201 })];

  it("pins the targets without a pin", () => {
    const targets: pins.Target[] = [
      { kind: "dir", id: 5 },
      { kind: "dir", id: 8 },
    ];
    expect(pins.toggle(pinned, targets)).toEqual({ op: "pin", targets: [{ kind: "dir", id: 8 }] });
  });

  it("unpins them when every one has a pin, and pins nothing when there is no target", () => {
    const targets: pins.Target[] = [
      { kind: "file", id: 201 },
      { kind: "dir", id: 5 },
    ];
    expect(pins.toggle(pinned, targets)).toEqual({ op: "unpin", pins: [2, 1] });
    expect(pins.toggle(pinned, [])).toEqual({ op: "pin", targets: [] });
  });
});

describe("dragging onto the pins", () => {
  it("drops before a row in its upper half and after it in its lower half", () => {
    expect(pins.dropAt(2, 100, 32, 110)).toBe(2);
    expect(pins.dropAt(2, 100, 32, 120)).toBe(3);
  });

  it("moves a pin to the line, counting the place it leaves", () => {
    expect(pins.movedTo(0, 3)).toBe(2);
    expect(pins.movedTo(3, 1)).toBe(1);
  });

  it("takes the folders of dragged items before their files", () => {
    expect(pins.targetsOf({ files: [201], dirs: [8], from: 5 })).toEqual([
      { kind: "dir", id: 8 },
      { kind: "file", id: 201 },
    ]);
  });
});

describe("the keys on a pin", () => {
  it("renames with F2, unpins with Delete or Ctrl+D, moves with Ctrl+Shift and an arrow, steps with an arrow", () => {
    expect(pins.pinKeyFor(press("F2"))).toBe("rename");
    expect(pins.pinKeyFor(press("Delete"))).toBe("unpin");
    expect(pins.pinKeyFor(press("D", { ctrlKey: true }))).toBe("unpin");
    expect(pins.pinKeyFor(press("ArrowUp", { ctrlKey: true, shiftKey: true }))).toBe("up");
    expect(pins.pinKeyFor(press("ArrowDown", { ctrlKey: true, shiftKey: true }))).toBe("down");
    expect(pins.pinKeyFor(press("ArrowDown"))).toBe("next");
    expect(pins.pinKeyFor(press("ArrowUp"))).toBe("previous");
  });

  it("leaves every other key alone", () => {
    expect(pins.pinKeyFor(press("ArrowDown", { shiftKey: true }))).toBeUndefined();
    expect(pins.pinKeyFor(press("ArrowUp", { ctrlKey: true }))).toBeUndefined();
    expect(pins.pinKeyFor(press("1", { altKey: true }))).toBeUndefined();
    expect(pins.pinKeyFor(press("Enter"))).toBeUndefined();
  });
});

describe("pinning over the fake API", () => {
  async function started() {
    const app = await startedApp();
    const p = await import("./pins");
    p.start();
    return { ...app, p };
  }

  it("pins, and unpins on the second Ctrl+D", async () => {
    const { api, p } = await started();
    await p.togglePinned([{ kind: "dir", id: 5 }]);
    expect(api.pinDir).toHaveBeenCalledWith(5, 0);
    expect(p.list.value.map((x) => x.name)).toEqual(["Art"]);
    expect(p.used.value).toBe(true);
    await p.togglePinned([{ kind: "dir", id: 5 }]);
    expect(p.list.value).toEqual([]);
    expect(p.used.value).toBe(true);
  });

  it("pins dragged items where the line is, and moves a pin dragged within", async () => {
    const { api, p } = await started();
    await p.pinAll([{ kind: "dir", id: 5 }]);
    await p.dropOn(0, { files: [201], dirs: [8], from: 5 });
    expect(api.pinDir).toHaveBeenLastCalledWith(8, 0);
    expect(api.pinFile).toHaveBeenLastCalledWith(201, 1);
    expect(p.list.value.map((x) => x.name)).toEqual(["Poses", "file_201.png", "Art"]);
    p.dragged.value = p.list.value[0]?.id ?? 0;
    await p.dropOn(3, null);
    expect(p.list.value.map((x) => x.name)).toEqual(["file_201.png", "Art", "Poses"]);
    expect(p.dragged.value).toBeNull();
  });

  it("opens a folder pin, and a file pin in the viewer among the files of its folder", async () => {
    const { s, p } = await started();
    const viewer = await import("./viewer");
    await p.pinAll([
      { kind: "dir", id: 7 },
      { kind: "file", id: 201 },
    ]);
    p.openNumbered(1);
    await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(7));
    p.openNumbered(2);
    await vi.waitFor(() => expect(viewer.file()).toBe(201));
    expect(s.location.value?.dir.id).toBe(5);
    p.openNumbered(9); // no ninth pin: nothing happens
  });

  it("reads the pins again after opening one, so a folder gone outside the app shows Not found", async () => {
    const { api, fake, p } = await started();
    await p.pinAll([{ kind: "dir", id: 7 }]);
    const pin = p.list.value[0];
    if (!pin) throw new Error("no pin");
    fake.pinAway(pin.id, "folder");
    await p.open(pin);
    await vi.waitFor(() => expect(p.list.value[0]?.away).toBe("folder"));
    expect(api.pins).toHaveBeenCalled();
  });

  it("keeps a name typed while the field is open, and nothing once it was closed", async () => {
    const { api, p } = await started();
    await p.pinAll([{ kind: "dir", id: 5 }]);
    const art = p.list.value[0];
    if (!art) throw new Error("no pin");
    p.renaming.value = art.id;
    await p.finishRename(art, "Poses to study");
    expect(api.renamePin).toHaveBeenCalledWith(art.id, "Poses to study");
    await p.finishRename(art, "Again");
    expect(api.renamePin).toHaveBeenCalledTimes(1);
  });
});
