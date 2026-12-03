// The question before a download over a fake API (boards 9 and 46): the
// first model asks for the pack first; each is accepted on its own; a text
// is read once when opened; nothing downloads on Cancel.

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
  const ask = await import("./licenceask");
  return { api, fake, models, ask };
}

describe("accepting the licences", () => {
  it("asks for the GPU pack first, then the model, each downloading once accepted", async () => {
    const { api, ask, models } = await fresh([packOf(), modelOf({ id: "a" })]);
    ask.ask("a");
    expect(ask.current()?.id).toBe("gpu-pack");
    await ask.accept();
    expect(api.downloadModel).toHaveBeenCalledWith("gpu-pack", "key-gpu-pack");
    expect(ask.current()?.id).toBe("a");
    await ask.accept();
    expect(ask.asking.value).toBeNull();
    expect(models.isWaiting("a")).toBe(true);
  });

  it("asks only for the model once the pack is in", async () => {
    const { ask } = await fresh([packOf({ state: "ready" }), modelOf({ id: "a" })]);
    ask.ask("a");
    expect(ask.asking.value?.ids).toEqual(["a"]);
  });

  it("downloads nothing on Cancel", async () => {
    const { api, ask } = await fresh([modelOf({ id: "a" })]);
    ask.ask("a");
    ask.cancel();
    expect(ask.asking.value).toBeNull();
    expect(api.downloadModel).not.toHaveBeenCalled();
  });

  it("reads a text the first time it is opened, and only then", async () => {
    const { api, ask, fake } = await fresh([modelOf({ id: "a" })]);
    fake.models.texts.set("a/model", { text: "Apache License", url: "" });
    ask.ask("a");
    await ask.toggle("a", "model");
    expect(ask.open.value.has("a/model")).toBe(true);
    expect(ask.texts.value.get("a/model")?.text).toBe("Apache License");
    await ask.toggle("a", "model");
    await ask.toggle("a", "model");
    expect(api.licenceText).toHaveBeenCalledTimes(1);
    expect(ask.asking.value?.ids).toEqual(["a"]);
  });

  it("asks for llama-server with the first model it runs, and not for a model the worker runs", async () => {
    const llama = packOf({ id: "llama", roles: ["runtime:llama-server"], licences: [] });
    const list = [packOf({ state: "ready" }), llama, modelOf({ id: "cap", served: true }), modelOf({ id: "a" })];
    const { ask } = await fresh(list);
    ask.ask("cap");
    expect(ask.asking.value?.ids).toEqual(["llama", "cap"]);
    ask.cancel();
    ask.ask("a");
    expect(ask.asking.value?.ids).toEqual(["a"]);
  });
});
