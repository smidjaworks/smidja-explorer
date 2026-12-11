// Find similar from any picture (board 71), over a fake API: what Go is
// asked about the files, once for those drawn together; why it cannot run;
// the tab it opens with the folder of the file when the screen has none;
// Layout instead while it cannot run by content (board 221); the files asked
// about again.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";
import { dupRow } from "./test/fakeDuplicates";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** Fresh modules: the API's fake, find similar, the tabs and the toast. */
async function started() {
  const { api, fake } = await freshApi();
  const fs = await import("./findsimilar");
  const tabs = await import("./tabs");
  const similar = await import("./similar");
  const notice = await import("./notice");
  return { api, fake, fs, tabs, similar, notice };
}

/** Lets the asking of the turn go out and come back. */
const settle = (): Promise<void> => new Promise((done) => setTimeout(done, 0));

describe("whether it can run", () => {
  it("asks Go once for the files drawn together, and only for those not known", async () => {
    const { api, fs } = await started();
    expect(fs.blockOf([1])).toBeUndefined();
    expect(fs.blockOf([2, 3])).toBeUndefined();
    await settle();
    expect(api.similarReady).toHaveBeenCalledTimes(1);
    expect(api.similarReady).toHaveBeenCalledWith([1, 2, 3]);
    fs.blockOf([1, 2]);
    await settle();
    expect(api.similarReady).toHaveBeenCalledTimes(1);
  });

  it("says the model is needed while none is in use", async () => {
    const { fake, fs } = await started();
    fake.lookalikes.inUse = false;
    fs.blockOf([1]);
    await settle();
    expect(fs.blockOf([1])).toBe("noModel");
  });

  it("says a file is not read yet, but runs on several while one of them is read", async () => {
    const { fake, fs } = await started();
    fake.lookalikes.unread = new Set([1, 2]);
    fs.blockOf([1, 2, 3]);
    await settle();
    expect(fs.blockOf([1])).toBe("notRead");
    expect(fs.blockOf([1, 2])).toBe("notRead");
    expect(fs.blockOf([1, 3])).toBeUndefined();
  });

  it("asks again about the files not read once the backlog moves, at most every five seconds", async () => {
    const { api, fake, fs } = await started();
    fake.lookalikes.unread = new Set([1]);
    fs.blockOf([1, 2]);
    await settle();
    fake.lookalikes.unread = new Set();
    fs.readMore(10_000);
    expect(fs.blockOf([1])).toBeUndefined();
    await settle();
    expect(api.similarReady).toHaveBeenLastCalledWith([1]);
    fake.lookalikes.unread = new Set([1]);
    fs.readMore(12_000);
    expect(fs.known.value.read.get(1)).toBe(true);
  });

  it("is offered on images that are there, not on other files or files gone", async () => {
    const { fs } = await started();
    expect(fs.offered(dupRow(1, "a.png"))).toBe(true);
    expect(fs.offered({ ...dupRow(2, "a.pdf"), kind: "document" })).toBe(false);
    expect(fs.offered({ ...dupRow(3, "b.png"), missing: true })).toBe(false);
    expect(fs.findable([1, 2, 9], [dupRow(1, "a.png"), { ...dupRow(2, "a.pdf"), kind: "document" }])).toEqual([1, 9]);
  });
});

describe("the one command", () => {
  it("opens board 25's tab, the scope's folder the one the file is in when none is given", async () => {
    const { api, fs, tabs, similar } = await started();
    await fs.findSimilarOf([dupRow(7, "coat.png")]);
    const tab = tabs.similarShown();
    expect(tab).toBeDefined();
    const search = similar.searchOf(tab ?? 0);
    expect(api.similarFolder).toHaveBeenCalledWith(7);
    expect(search?.dir).toBe(4);
    expect(search?.dirName).toBe("Pictures");
    expect(search?.name).toBe("coat.png");
  });

  it("keeps the folder the screen gives, and asks for images like several", async () => {
    const { api, fs, tabs, similar } = await started();
    await fs.findSimilarOf([dupRow(7, "a.png"), dupRow(8, "b.png")], { dir: 12, name: "Coats" });
    const search = similar.searchOf(tabs.similarShown() ?? 0);
    expect(api.similarFolder).not.toHaveBeenCalled();
    expect(search?.files).toEqual([7, 8]);
    expect(search?.dirName).toBe("Coats");
    expect(search?.name).toBe("");
  });

  it("opens on Layout while it cannot run by content (board 221)", async () => {
    const { fake, fs, tabs, similar, api } = await started();
    fake.lookalikes.inUse = false;
    fs.blockOf([7]);
    await settle();
    await fs.findSimilarOf([dupRow(7, "a.png")]);
    const search = similar.searchOf(tabs.similarShown() ?? 0);
    expect(search?.by).toBe("layout");
    expect(api.findSimilarByLayout).toHaveBeenCalled();
    expect(api.findSimilar).not.toHaveBeenCalled();
  });

  it("opens on Layout too while the model features are off", async () => {
    const { api, fs, tabs, similar } = await started();
    const models = await import("./models");
    const st = await api.models();
    models.state.value = { ...st, features: { ...st.features, on: false, reason: "driver_old" } };
    expect(fs.blockOf([7])).toBe("noCard");
    await fs.findSimilarOf([dupRow(7, "a.png")]);
    expect(similar.searchOf(tabs.similarShown() ?? 0)?.by).toBe("layout");
  });

  it("does nothing for a file that is not an image", async () => {
    const { fs, tabs } = await started();
    await fs.findSimilarOf([{ ...dupRow(7, "a.pdf"), kind: "document" }]);
    expect(tabs.similarShown()).toBeUndefined();
  });

  it("knows Shift+S from S alone and from Ctrl+Shift+S", async () => {
    const { fs } = await started();
    const key = (init: KeyboardEventInit): KeyboardEvent => new KeyboardEvent("keydown", init);
    expect(fs.isFindKey(key({ key: "S", shiftKey: true }))).toBe(true);
    expect(fs.isFindKey(key({ key: "s" }))).toBe(false);
    expect(fs.isFindKey(key({ key: "S", shiftKey: true, ctrlKey: true }))).toBe(false);
  });
});
