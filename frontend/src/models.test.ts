// The model manager's screen over a fake API (board 9): downloads one at a
// time with the rest waiting, a model waiting for the pack, the speed from
// the events, and the questions before a switch and a removal.

import { describe, expect, it, vi } from "vitest";
import { freshApi } from "./test/app";
import { modelOf, modelsStateOf, packOf } from "./test/fakeModels";
import type { Model } from "./api";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

async function fresh(list: Model[]) {
  const { api, fake } = await freshApi();
  fake.models.state = modelsStateOf(list);
  const models = await import("./models");
  await models.load();
  return { api, fake, models };
}

describe("the downloads", () => {
  it("go one at a time: a second waits, and starts when the first is no longer downloading", async () => {
    const { api, fake, models } = await fresh([modelOf({ id: "a" }), modelOf({ id: "b" })]);
    await models.download("a", "key-a");
    await models.download("b", "key-b");
    expect(api.downloadModel).toHaveBeenCalledTimes(1);
    expect(models.isWaiting("b")).toBe(true);
    fake.models.state.models = fake.models.state.models.map((m) => (m.id === "a" ? { ...m, state: "checking" } : m));
    await models.changed({ rev: 2, id: "a", state: "checking", done: 1, total: 1 });
    expect(api.downloadModel).toHaveBeenLastCalledWith("b", "key-b");
    expect(models.isWaiting("b")).toBe(false);
  });

  it("leave the queue on Cancel, before they start", async () => {
    const { api, models } = await fresh([modelOf({ id: "a", state: "downloading" }), modelOf({ id: "b" })]);
    await models.download("b", "key-b");
    models.cancelWaiting("b");
    expect(models.isWaiting("b")).toBe(false);
    expect(api.downloadModel).not.toHaveBeenCalled();
  });

  it("of a model wait for the GPU pack to be ready", async () => {
    const { api, fake, models } = await fresh([packOf({ state: "checking" }), modelOf({ id: "a" })]);
    await models.download("a", "key-a");
    expect(api.downloadModel).not.toHaveBeenCalled();
    fake.models.state.models = fake.models.state.models.map((m) =>
      m.kind === "runtime" ? { ...m, state: "ready" } : m,
    );
    await models.load();
    expect(api.downloadModel).toHaveBeenCalledWith("a", "key-a");
  });

  it("resume through the queue, and pause at once", async () => {
    const { api, models } = await fresh([
      modelOf({ id: "a", state: "downloading" }),
      modelOf({ id: "b", state: "paused" }),
    ]);
    await models.resume("b");
    expect(api.resumeModel).not.toHaveBeenCalled();
    await models.pause("a");
    expect(api.pauseModel).toHaveBeenCalledWith("a");
    expect(api.resumeModel).toHaveBeenCalledWith("b");
  });

  it("note the bytes of each event for the speed", async () => {
    const { models } = await fresh([modelOf({ id: "a", state: "downloading" })]);
    await models.changed({ rev: 1, id: "a", state: "downloading", done: 0, total: 100 }, 0);
    await models.changed({ rev: 2, id: "a", state: "downloading", done: 50, total: 100 }, 2000);
    expect(models.samples.value.get("a")).toEqual([
      { done: 0, atMs: 0 },
      { done: 50, atMs: 2000 },
    ]);
  });

  it("keep why an action was refused", async () => {
    const { models } = await fresh([modelOf({ id: "a" })]);
    await models.download("a", "wrong");
    expect(models.refused.value?.reason).toBe("licence_not_accepted");
    models.dismiss();
    expect(models.refused.value).toBeNull();
  });
});

describe("the roles", () => {
  it("switch only once asked: an embedder becomes pending, and the switch can be given up", async () => {
    const { api, models } = await fresh([
      modelOf({ id: "big", roles: ["embedder:image"], state: "ready", active: ["embedder:image"] }),
      modelOf({ id: "base", roles: ["embedder:image"], state: "ready" }),
    ]);
    models.askSwitch("embedder:image", "base");
    expect(api.selectModel).not.toHaveBeenCalled();
    await models.confirmSwitch();
    expect(api.selectModel).toHaveBeenCalledWith("embedder:image", "base");
    expect(models.byId("base")?.pending).toEqual(["embedder:image"]);
    await models.cancelSwitch("embedder:image");
    expect(models.byId("base")?.pending).toEqual([]);
  });

  it("tell how far the pending model has read the library", async () => {
    const { models } = await fresh([]);
    models.progress.value = [{ model: "base", role: "embedder:image", pending: 90, running: 5, failed: 5, done: 100 }];
    expect(models.readingOf("base", "embedder:image")).toEqual({ done: 100, total: 200 });
    expect(models.readingOf("other", "embedder:image")).toBeNull();
  });

  it("remove a model only once asked", async () => {
    const { api, models } = await fresh([modelOf({ id: "a", state: "ready" })]);
    models.askRemove("a");
    models.closeQuestion();
    expect(models.removing.value).toBe("");
    models.askRemove("a");
    await models.confirmRemove();
    expect(api.removeModel).toHaveBeenCalledWith("a");
    expect(models.byId("a")?.state).toBe("");
  });
});

describe("Check for new models", () => {
  it("reads off while the catalogue has no address, and names nothing downloaded", async () => {
    const { api, models } = await fresh([modelOf({ id: "a" })]);
    expect(models.checkLook()).toEqual({ kind: "off" });
    await models.check();
    expect(api.checkForModels).toHaveBeenCalledTimes(1);
    expect(models.checkLook()).toEqual({ kind: "off" });
    expect(api.downloadModel).not.toHaveBeenCalled();
  });

  it("says when it last looked, why it failed, or why the call was refused", async () => {
    const { fake, models } = await fresh([]);
    fake.models.state.updates = { on: true, url: "https://example.org/c.json", custom: false, checkedMs: 0 };
    await models.load();
    expect(models.checkLook()).toEqual({ kind: "never" });
    fake.models.check = { status: "done", reason: "", detail: "", fetched: true, version: 2, checkedMs: 5000 };
    await models.check();
    expect(models.checkLook()).toEqual({ kind: "done", atMs: 5000 });
    fake.models.check = {
      status: "failed",
      reason: "catalogue_status",
      detail: "404",
      fetched: true,
      version: 2,
      checkedMs: 5000,
    };
    await models.check();
    expect(models.checkLook()).toEqual({ kind: "failed", reason: "catalogue_status", detail: "404" });
    fake.refuse("model_busy");
    await models.check();
    expect(models.checkLook().kind).toBe("error");
  });
});
