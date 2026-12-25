// The list of the Descriptions tab (boards 96 and 239): a page whose
// read failed asked again, Best match taken while words are searched, Ctrl picking,
// the whole texts copied, a list read again in place, one held while
// Reading walks it, and what a closed tab keeps. Its query is in
// descriptionsquery.test.ts, Reading in descriptionsreading.test.ts.

import { describe, expect, it, vi } from "vitest";
import type { DescriptionRow } from "./api";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** A described picture's row. */
const rowOf = (file: number, text = `picture ${file}`): DescriptionRow => ({
  file,
  name: `img${file}.png`,
  dirPath: "D:\\Refs",
  text,
  cutStart: false,
  cutEnd: false,
  marks: [],
  model: "qwen",
  current: true,
  edited: false,
  madeMs: 0,
  state: "described",
  reason: "",
  score: 0,
});

/** As many pictures, their files from 1. */
const many = (count: number): DescriptionRow[] => Array.from({ length: count }, (_, i) => rowOf(i + 1));

/** The list read over these rows. */
async function listed(rows: DescriptionRow[]) {
  const { api, fake } = await freshApi();
  fake.descriptions.rows = rows;
  const dv = await import("./descriptionsview");
  await dv.load();
  return { api, fake, dv };
}

describe("descriptionsview", () => {
  it("asks for a page whose read failed when it next comes on screen, not while it stays there", async () => {
    const { api, dv } = await listed(many(450));
    api.descriptionList.mockRejectedValueOnce(new Error("disk gone"));
    dv.want(190, 210);
    const problem = await import("./problem");
    await vi.waitFor(() => expect(problem.problem.value).not.toBeNull());
    const calls = api.descriptionList.mock.calls.length;
    dv.want(195, 215);
    expect(api.descriptionList).toHaveBeenCalledTimes(calls);
    dv.want(0, 20);
    dv.want(190, 210);
    await vi.waitFor(() => expect(dv.rows.value.size).toBe(400));
  });

  it("sorts by best match while words are searched, and goes back to newest after", async () => {
    await freshApi();
    const dv = await import("./descriptionsview");
    await dv.setText("torn");
    expect(dv.query.value.sort).toBe("best");
    expect(dv.query.value.text).toBe("torn");
    await dv.setText("");
    expect(dv.query.value.sort).toBe("newest");
  });

  it("picks a row beside the chosen one with Ctrl, and lets it go again", async () => {
    const { dv } = await listed(many(3));
    expect(dv.pickedFiles()).toEqual([1]);
    dv.flip(2);
    expect(dv.pickedFiles().sort()).toEqual([1, 3]);
    dv.flip(2);
    expect(dv.pickedFiles()).toEqual([1]);
  });

  it("picks every row the query finds with Ctrl+A, the rows not read yet too (board 113, D6)", async () => {
    const { dv } = await listed(many(450));
    expect(dv.rows.value.size).toBe(200);
    dv.pickPlaces([0, 1, 2]);
    expect(dv.pickedFiles().sort((a, b) => a - b)).toEqual([1, 2, 3]);
    dv.pickPlaces(Array.from({ length: 450 }, (_, i) => i));
    await vi.waitFor(() => expect(dv.picked.value.size).toBe(450));
  });

  it("picks a run over rows not read yet whole, unless another row is chosen first", async () => {
    const { dv } = await listed(many(1000));
    const run = Array.from({ length: 701 }, (_, i) => i);
    dv.pickPlaces(run);
    await vi.waitFor(() => expect(dv.picked.value.size).toBe(701));
    expect(dv.picked.value.has(701)).toBe(true);
    expect(dv.picked.value.has(702)).toBe(false);
    dv.pickPlaces(run);
    dv.choose(3);
    await new Promise((done) => setTimeout(done, 0));
    expect(dv.pickedFiles()).toEqual([4]);
  });

  it("opens the picked pictures in a tab of their own, under the title given", async () => {
    const { api } = await freshApi();
    const dv = await import("./descriptionsview");
    const tabs = await import("./tabs");
    const similar = await import("./similar");
    await dv.openPicked([101, 102], { title: "2 pictures", body: "picked" });
    expect(api.rows).toHaveBeenCalledWith([101, 102]);
    const tab = tabs.activeTab();
    expect(tab?.kind).toBe("similar");
    expect(similar.searchOf(tab?.id ?? 0)?.view?.title).toBe("2 pictures");
  });

  it("copies the whole texts of the pictures picked, in the list's order", async () => {
    const { api, dv } = await listed(many(3));
    dv.choose(2);
    dv.flip(0);
    await dv.copyPicked();
    expect(api.descriptionRowsOf).toHaveBeenCalledWith(expect.objectContaining({ text: "" }), [1, 3]);
    expect(api.copyText).toHaveBeenCalledWith("picture 1\npicture 3");
  });
});

describe("a list read again after a change", () => {
  it("keeps what is picked, chosen and on screen, where the pictures went", async () => {
    const { fake, dv } = await listed(many(450));
    dv.want(380, 420);
    await vi.waitFor(() => expect(dv.rows.value.size).toBe(450));
    dv.choose(390);
    dv.flip(391);
    fake.descriptions.rows = [rowOf(900), ...many(450)];
    await dv.reload();
    expect(dv.total.value).toBe(451);
    expect(dv.chosenRow()?.file).toBe(391);
    expect(dv.cursor.value).toBe(391);
    expect(dv.pickedFiles()).toEqual([391, 392]);
    expect(dv.rows.value.has(400)).toBe(true);
  });

  it("keeps the chosen place when the picture went, and starts another query at its top", async () => {
    const { fake, dv } = await listed(many(5));
    dv.choose(4);
    fake.descriptions.rows = many(4);
    await dv.reload();
    expect(dv.chosenRow()?.file).toBe(4);
    const look = await import("./descriptionslook");
    look.scrolled("lines", 500);
    await dv.setSort("name");
    expect(look.topOf("lines")).toBe(0);
    expect(dv.picked.value.size).toBe(0);
  });
});

describe("a held list", () => {
  it("keeps its order, the rows not read yet too, and reads them by their files", async () => {
    const { api, fake, dv } = await listed(many(450));
    await dv.hold();
    expect(dv.fileOrder()).toHaveLength(450);
    fake.descriptions.rows = [...many(450)].reverse();
    dv.want(300, 310);
    await vi.waitFor(() => expect(dv.rows.value.get(305)?.file).toBe(306));
    expect(api.descriptionRowsOf).toHaveBeenCalledTimes(1);
    dv.want(302, 320); // in the same run: not asked again
    expect(api.descriptionRowsOf).toHaveBeenCalledTimes(1);
    expect(dv.placeOf(306)).toBe(305);
    dv.moveTo(0);
    await dv.letGo(); // read again, as Go has it now
    expect(dv.rows.value.get(0)?.file).toBe(450);
  });

  it("is not read again when nothing changed", async () => {
    const { api, dv } = await listed(many(3));
    await dv.hold();
    await dv.letGo();
    expect(api.descriptionList).toHaveBeenCalledTimes(1);
  });
});

describe("a closed tab", () => {
  it("keeps its first page and the chosen row, so opened again it shows them at once", async () => {
    const { dv } = await listed(many(450));
    const tab = await import("./descriptionstab");
    dv.want(0, 450);
    await vi.waitFor(() => expect(dv.rows.value.size).toBe(450));
    dv.choose(300);
    tab.closed();
    expect(dv.rows.value.size).toBe(dv.PAGE + 1);
    expect(dv.chosenRow()?.file).toBe(301);
    expect(dv.placeOf(301)).toBe(300);
    expect(dv.placeOf(440)).toBe(-1);
    const again = tab.open();
    expect(dv.rows.value.get(0)?.file).toBe(1);
    await again;
    expect(dv.chosenRow()?.file).toBe(301);
    expect(dv.rows.value.size).toBeGreaterThanOrEqual(2 * dv.PAGE);
  });
});
