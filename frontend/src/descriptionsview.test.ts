// The Descriptions tab's state (board 96): when a When starts, the pages a
// span of rows falls in, the query as Go reads it, Best match taken while
// words are searched, the choices kept between runs, and Ctrl picking.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("descriptionsview", () => {
  it("starts Today at midnight and the last 7 days a week back", async () => {
    const dv = await import("./descriptionsview");
    const now = new Date(2026, 11, 3, 15, 30).getTime();
    expect(dv.sinceOf("any", now)).toBe(0);
    expect(dv.sinceOf("today", now)).toBe(new Date(2026, 11, 3).getTime());
    expect(dv.sinceOf("week", now)).toBe(now - 7 * 86_400_000);
  });

  it("reads the pages a span of rows falls in", async () => {
    const dv = await import("./descriptionsview");
    expect(dv.pagesOf(0, 0)).toEqual([]);
    expect(dv.pagesOf(190, 210)).toEqual([0, 1]);
    expect(dv.pagesOf(400, 401)).toEqual([2]);
  });

  it("sorts by best match while words are searched, and goes back to newest after", async () => {
    await freshApi();
    const dv = await import("./descriptionsview");
    await dv.setText("torn");
    expect(dv.query.value.sort).toBe("best");
    expect(dv.toApi(dv.query.value).text).toBe("torn");
    await dv.setText("");
    expect(dv.query.value.sort).toBe("newest");
  });

  it("keeps its choices between runs, not the text, and reads back only what it knows", async () => {
    await freshApi();
    const dv = await import("./descriptionsview");
    await dv.setBy("meaning");
    await dv.setShow("failed");
    await dv.setText("dragon");
    const kept = dv.kept();
    dv.query.value = dv.DEFAULT;
    dv.restore(kept);
    expect(dv.query.value).toMatchObject({ by: "meaning", show: "failed", text: "" });
    dv.restore('{"by":"sideways","show":7}');
    expect(dv.query.value).toMatchObject({ by: "words", show: "described" });
    dv.restore("not json");
    expect(dv.query.value.by).toBe("words");
  });

  it("picks a row beside the chosen one with Ctrl, and lets it go again", async () => {
    const { fake } = await freshApi();
    fake.descriptions.rows = [1, 2, 3].map((file) => ({
      file,
      name: `img${file}.png`,
      dirPath: "D:\\Refs",
      text: `picture ${file}`,
      cutStart: false,
      cutEnd: false,
      marks: [],
      model: "qwen",
      current: true,
      edited: false,
      madeMs: 0,
      state: "described" as const,
      reason: "",
      score: 0,
    }));
    const dv = await import("./descriptionsview");
    await dv.load();
    expect(dv.pickedFiles()).toEqual([1]);
    dv.flip(2);
    expect(dv.pickedFiles().sort()).toEqual([1, 3]);
    dv.flip(2);
    expect(dv.pickedFiles()).toEqual([1]);
  });

  it("picks every row the query finds with Ctrl+A, the rows not read yet too (board 113, D6)", async () => {
    const { fake } = await freshApi();
    fake.descriptions.rows = Array.from({ length: 450 }, (_, i) => ({
      file: i + 1,
      name: `img${i + 1}.png`,
      dirPath: "D:\\Refs",
      text: `picture ${i + 1}`,
      cutStart: false,
      cutEnd: false,
      marks: [],
      model: "qwen",
      current: true,
      edited: false,
      madeMs: 0,
      state: "described" as const,
      reason: "",
      score: 0,
    }));
    const dv = await import("./descriptionsview");
    await dv.load();
    expect(dv.rows.value.size).toBe(200);
    dv.pickPlaces([0, 1, 2]);
    expect(dv.pickedFiles().sort((a, b) => a - b)).toEqual([1, 2, 3]);
    dv.pickPlaces(Array.from({ length: 450 }, (_, i) => i));
    await vi.waitFor(() => expect(dv.picked.value.size).toBe(450));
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
});

describe("a closed tab", () => {
  it("keeps its first page and the chosen row, so opened again it shows them at once", async () => {
    const { fake } = await freshApi();
    fake.descriptions.rows = Array.from({ length: 450 }, (_, i) => ({
      file: 1000 + i,
      name: `img${1000 + i}.png`,
      dirPath: "D:\\Refs",
      text: "A knight.",
      cutStart: false,
      cutEnd: false,
      marks: [],
      model: "qwen",
      current: true,
      edited: false,
      madeMs: 1,
      state: "described",
      reason: "",
      score: 0,
    }));
    const dv = await import("./descriptionsview");
    await dv.load();
    dv.want(0, 450);
    await vi.waitFor(() => expect(dv.rows.value.size).toBe(450));
    dv.choose(300);
    dv.closed();
    expect(dv.rows.value.size).toBe(dv.PAGE + 1);
    expect(dv.chosenRow()?.file).toBe(1300);
    expect(dv.placeOf(1300)).toBe(300);
    expect(dv.placeOf(1400)).toBe(-1);
    const again = dv.open();
    expect(dv.rows.value.get(0)?.file).toBe(1000);
    await again;
    expect(dv.rows.value.size).toBe(dv.PAGE);
    expect(dv.rows.value.get(0)?.file).toBe(1000);
  });
});
