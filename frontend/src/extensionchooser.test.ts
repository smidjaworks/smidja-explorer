import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "./api";
import type { ChooserPage, ChooserRow } from "./api";
import * as chooser from "./extensionchooser";
import type { ChooserFor } from "./extensionchooser";

vi.mock("./api", async (importOriginal) => {
  const { toApiError, failInto } = await import("./apiError");
  return {
    ...(await importOriginal<typeof import("./api")>()),
    toApiError,
    failInto,
    extensionChooseIn: vi.fn(),
    extensionChooserList: vi.fn(),
  };
});

const folder = (key: string, count = 0): ChooserRow => ({
  key,
  name: key.slice(key.lastIndexOf("/") + 1),
  kind: "folder",
  count,
  file: 0,
  thumbV: "",
  detail: "",
  path: key,
});

const file = (id: number, path: string, thumbV = ""): ChooserRow => ({
  key: `:${id}`,
  name: path.slice(path.lastIndexOf("/") + 1),
  kind: "file",
  count: 0,
  file: id,
  thumbV,
  detail: "",
  path,
});

/** A page of a folder's rows. */
function page(at: string, items: ChooserRow[], more: Partial<ChooserPage> = {}): ChooserPage {
  const folders = items.filter((i) => i.kind === "folder").length;
  return {
    pick: "file",
    scoped: true,
    held: true,
    folder: at,
    crumbs: at === "" ? [] : at.split("/"),
    items,
    folders,
    files: items.length - folders,
    after: 0,
    value: "",
    ...more,
  };
}

const FIELD: ChooserFor = {
  kept: () => "d1",
  form: "rule",
  field: "like",
  name: "Rule engine",
  label: "Like this picture",
  clearable: false,
};
const AT = { dialog: "d1", form: "rule", field: "like" };
const HANDS = page("Refs/hands", [
  folder("Refs/hands/grip", 48),
  file(1, "Refs/hands/a.jpg", "v1"),
  file(2, "Refs/hands/b.jpg"),
]);

/** Lets the promises of a read settle. */
const settled = async (): Promise<void> => {
  await Promise.resolve();
  await Promise.resolve();
};

/** The chooser open, as the tests read it. */
function now(): chooser.ChooserOpen {
  const open = chooser.open.value;
  if (!open) throw new Error("no chooser is open");
  return open;
}

beforeEach(() => {
  vi.mocked(api.extensionChooseIn).mockReset().mockResolvedValue(HANDS);
  vi.mocked(api.extensionChooserList).mockReset();
});

afterEach(() => {
  chooser.cancel();
  vi.useRealTimers();
});

describe("an extension's chooser", () => {
  it("opens on the field's value: loading until Go answers, then its folder with the value picked", async () => {
    vi.mocked(api.extensionChooseIn).mockResolvedValue({ ...HANDS, value: ":2" });
    void chooser.chooseFile(FIELD, 2);
    expect(now().page).toBeNull();
    expect(api.extensionChooseIn).toHaveBeenCalledWith(AT, { folder: "", file: 2 });
    await settled();
    expect(now().rows.map((r) => r.key)).toEqual(["Refs/hands/grip", ":1", ":2"]);
    expect(now().value).toBe(":2");
  });

  it("chooses the picked file: the field is answered with its ID, and its name, thumbnail and folder are kept", async () => {
    const answer = chooser.chooseFile(FIELD, undefined);
    await settled();
    expect(chooser.choice(now())).toBeNull(); // nothing picked, and a folder is not a file
    chooser.pick("Refs/hands/grip");
    expect(chooser.choice(now())).toBeNull();
    chooser.choose();
    expect(chooser.open.value).not.toBeNull();
    chooser.pick(":1");
    chooser.choose();
    expect(await answer).toBe(1);
    expect(chooser.open.value).toBeNull();
    expect(chooser.chosen.value.get(1)).toEqual({ name: "a.jpg", folder: "Refs/hands", src: "/thumb/1?v=v1" });
  });

  it("chooses a folder: the picked one, else the open one, never the top", async () => {
    vi.mocked(api.extensionChooseIn).mockResolvedValue(page("", [folder("Refs")], { pick: "folder" }));
    vi.mocked(api.extensionChooserList).mockResolvedValue(page("Refs", [folder("Refs/hands")], { pick: "folder" }));
    const answer = chooser.chooseFolder({ ...FIELD, field: "folder" }, "");
    await settled();
    expect(api.extensionChooseIn).toHaveBeenCalledWith({ ...AT, field: "folder" }, { folder: "", file: 0 });
    expect(chooser.choice(now())).toBeNull();
    chooser.go("Refs");
    await settled();
    expect(api.extensionChooserList).toHaveBeenLastCalledWith(
      { ...AT, field: "folder" },
      { folder: "Refs", query: "", after: 0 },
    );
    expect(chooser.choice(now())).toEqual({ folder: "Refs" });
    chooser.pick("Refs/hands");
    expect(chooser.choice(now())).toEqual({ folder: "Refs/hands" });
    chooser.choose();
    expect(await answer).toBe("Refs/hands");
  });

  it("clears a field that may be cleared: a file field with undefined, a folder field with an empty path", async () => {
    const file = chooser.chooseFile({ ...FIELD, clearable: true }, 2);
    await settled();
    chooser.clear();
    expect(await file).toBeUndefined();
    expect(chooser.open.value).toBeNull();
    vi.mocked(api.extensionChooseIn).mockResolvedValue(page("", [folder("Refs")], { pick: "folder" }));
    const dir = chooser.chooseFolder({ ...FIELD, field: "folder", clearable: true }, "Refs");
    await settled();
    chooser.clear();
    expect(await dir).toBe("");
  });

  it("offers no Clear for a field that may not be cleared", async () => {
    void chooser.chooseFile(FIELD, 2);
    await settled();
    chooser.clear();
    expect(chooser.open.value).not.toBeNull();
  });

  it("answers with nothing on Cancel, and when another chooser takes its place", async () => {
    const first = chooser.chooseFile(FIELD, undefined);
    const second = chooser.chooseFile(FIELD, undefined);
    expect(await first).toBeNull();
    await settled();
    chooser.cancel();
    expect(await second).toBeNull();
    expect(chooser.open.value).toBeNull();
  });

  it("keeps the rows shown while another folder is read, and goes up with the folder left picked", async () => {
    void chooser.chooseFile(FIELD, undefined);
    await settled();
    let answer: (p: ChooserPage) => void = () => undefined;
    vi.mocked(api.extensionChooserList).mockReturnValue(new Promise((resolve) => (answer = resolve)));
    chooser.up();
    expect(api.extensionChooserList).toHaveBeenLastCalledWith(AT, { folder: "Refs", query: "", after: 0 });
    expect(now().rows).toHaveLength(3);
    answer(page("Refs", [folder("Refs/arms"), folder("Refs/hands")]));
    await settled();
    expect(now().rows.map((r) => r.key)).toEqual(["Refs/arms", "Refs/hands"]);
    expect(now().value).toBe("Refs/hands");
    chooser.navigate(0);
    expect(api.extensionChooserList).toHaveBeenLastCalledWith(AT, { folder: "", query: "", after: 0 });
  });

  it("drops the reply of a read a later one replaced", async () => {
    void chooser.chooseFile(FIELD, undefined);
    await settled();
    let slow: (p: ChooserPage) => void = () => undefined;
    vi.mocked(api.extensionChooserList).mockReturnValueOnce(new Promise((resolve) => (slow = resolve)));
    vi.mocked(api.extensionChooserList).mockResolvedValueOnce(page("Refs/hands/grip", []));
    chooser.go("Refs");
    chooser.go("Refs/hands/grip");
    await settled();
    slow(page("Refs", [folder("Refs/hands")]));
    await settled();
    expect(now().page?.folder).toBe("Refs/hands/grip");
    expect(now().rows).toEqual([]);
  });

  it("finds once the typing rests, below the open folder; the words show at once and the old rows stay", async () => {
    void chooser.chooseFile(FIELD, undefined);
    await settled();
    vi.useFakeTimers();
    const found = page("Refs/hands", [{ ...file(9, "Refs/hands/grip/palm.png"), detail: "grip" }]);
    vi.mocked(api.extensionChooserList).mockResolvedValue(found);
    chooser.find("pa");
    chooser.find("palm ");
    expect(now().query).toBe("palm ");
    expect(now().found).toBe("");
    expect(api.extensionChooserList).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(chooser.FIND_WAIT_MS);
    expect(api.extensionChooserList).toHaveBeenCalledTimes(1);
    expect(api.extensionChooserList).toHaveBeenCalledWith(AT, { folder: "Refs/hands", query: "palm", after: 0 });
    expect(now().found).toBe("palm");
    expect(now().rows.map((r) => r.key)).toEqual([":9"]);
    expect(now().value).toBe("");
  });

  it("adds the next page to the rows, once, and asks for none past the end", async () => {
    vi.mocked(api.extensionChooseIn).mockResolvedValue({ ...HANDS, after: 3 });
    void chooser.chooseFile(FIELD, undefined);
    await settled();
    chooser.pick(":1");
    vi.mocked(api.extensionChooserList).mockResolvedValue(page("Refs/hands", [file(3, "Refs/hands/c.jpg")]));
    chooser.more();
    chooser.more();
    expect(api.extensionChooserList).toHaveBeenCalledTimes(1);
    expect(api.extensionChooserList).toHaveBeenCalledWith(AT, { folder: "Refs/hands", query: "", after: 3 });
    await settled();
    expect(now().rows.map((r) => r.key)).toEqual(["Refs/hands/grip", ":1", ":2", ":3"]);
    expect(now().value).toBe(":1");
    chooser.more();
    expect(api.extensionChooserList).toHaveBeenCalledTimes(1);
  });

  it("shows a read that failed and reads it again with Try again", async () => {
    void chooser.chooseFile(FIELD, undefined);
    await settled();
    const refusal = new Error("gone", { cause: { code: "not_found", reason: "folder_unknown", message: "no" } });
    vi.mocked(api.extensionChooserList).mockRejectedValueOnce(refusal);
    chooser.go("Refs/hands/grip");
    await settled();
    expect(now().failed?.reason).toBe("folder_unknown");
    vi.mocked(api.extensionChooserList).mockResolvedValue(page("Refs/hands/grip", []));
    chooser.retry();
    await settled();
    expect(now().failed).toBeNull();
    expect(now().page?.folder).toBe("Refs/hands/grip");
    expect(api.extensionChooserList).toHaveBeenLastCalledWith(AT, { folder: "Refs/hands/grip", query: "", after: 0 });
  });

  it("closes with nothing chosen when Go no longer keeps the field's view", async () => {
    const gone = new Error("gone", { cause: { code: "not_found", reason: "extension_dialog_gone", message: "no" } });
    vi.mocked(api.extensionChooseIn).mockRejectedValue(gone);
    const answer = chooser.chooseFolder(FIELD, "Refs");
    expect(await answer).toBeNull();
    expect(chooser.open.value).toBeNull();
  });

  it("asks Go by the ID its view is kept by now", async () => {
    let kept = "s1";
    void chooser.chooseFile({ ...FIELD, kept: () => kept }, undefined);
    await settled();
    kept = "s2";
    vi.mocked(api.extensionChooserList).mockResolvedValue(page("Refs", []));
    chooser.go("Refs");
    expect(api.extensionChooserList).toHaveBeenLastCalledWith(
      { ...AT, dialog: "s2" },
      { folder: "Refs", query: "", after: 0 },
    );
  });
});
