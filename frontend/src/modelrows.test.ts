// How a model's state reads on the Models tab (board 9): the word, the
// colour, the button, the bar, and what a role lists.

import { describe, expect, it } from "vitest";
import {
  actionOf,
  countOf,
  detailValue,
  lookOf,
  modelsIn,
  percentOf,
  removable,
  stateOf,
  usedBytes,
} from "./modelrows";
import { modelOf, packOf } from "./test/fakeModels";

const TAGGER = "tagger:image";

describe("a model's look", () => {
  it("follows the manager's state and detail, in the order they come", () => {
    const cases: [Partial<Parameters<typeof modelOf>[0]>, string][] = [
      [{}, "notInstalled"],
      [{ supported: false }, "unsupported"],
      [{ state: "downloading" }, "downloading"],
      [{ state: "paused" }, "paused"],
      [{ state: "paused", detail: "disk_full" }, "diskFull"],
      [{ state: "paused", detail: "network" }, "network"],
      [{ state: "checking" }, "checking"],
      [{ state: "checking", detail: "waiting_worker" }, "checkWorker"],
      [{ state: "checking", detail: "waiting_runtime" }, "checkPack"],
      [{ state: "checking", detail: "waiting:vram" }, "checkCard"],
      [{ state: "ready" }, "ready"],
      [{ state: "ready", active: [TAGGER] }, "active"],
      [{ state: "ready", pending: [TAGGER] }, "becomingActive"],
      [{ state: "failed", detail: "sha256:model.onnx" }, "badFile"],
      [{ state: "failed", detail: "file_in_the_way:model.onnx" }, "inTheWay"],
      [{ state: "failed", detail: "load:model_invalid" }, "loadFailed"],
      [{ state: "failed", detail: "manifest" }, "failed"],
      [{ state: "failed_check", detail: "tag:1girl:anime.png" }, "failedTest"],
      [{ state: "disabled" }, "notLoaded"],
    ];
    for (const [m, look] of cases) expect(lookOf(modelOf({ id: "x", ...m }), TAGGER, false)).toBe(look);
  });

  it("is waiting while queued behind another, and the pack is tried rather than checked", () => {
    expect(lookOf(modelOf({ id: "x" }), TAGGER, true)).toBe("waiting");
    expect(lookOf(packOf({ state: "checking" }), null, false)).toBe("trying");
    expect(lookOf(packOf({ state: "failed", detail: "pack_file:cudnn64_9.dll" }), null, false)).toBe("packFile");
    expect(detailValue("pack_file:cudnn64_9.dll")).toBe("cudnn64_9.dll");
    expect(detailValue("cosine:0.9800:a.png")).toBe("0.9800:a.png");
  });

  it("gives the row its colour and button", () => {
    const ready = modelOf({ id: "x", state: "ready" });
    expect(stateOf("diskFull")).toBe("paused");
    expect(stateOf("becomingActive")).toBe("done");
    expect(actionOf("notInstalled", ready)).toBe("download");
    expect(actionOf("waiting", ready)).toBe("cancel");
    expect(actionOf("ready", ready)).toBe("activate");
    expect(actionOf("ready", packOf({ state: "ready" }))).toBeNull();
    expect(actionOf("active", ready)).toBeNull();
    expect(actionOf("diskFull", ready)).toBe("changeFolder");
    expect(actionOf("notLoaded", ready)).toBe("tryAgain");
    expect(actionOf("failedTest", ready)).toBe("downloadAgain");
  });
});

describe("the rows of the tab", () => {
  it("fill the bar with the bytes, and in full while checked", () => {
    expect(percentOf(modelOf({ id: "x", state: "downloading", done: 41, total: 100 }))).toBe(41);
    expect(percentOf(modelOf({ id: "x", state: "checking", done: 0, total: 100 }))).toBe(100);
    expect(percentOf(modelOf({ id: "x", total: 0 }))).toBe(0);
  });

  it("offer Remove only for an installed model that is in no role and not working", () => {
    expect(removable(modelOf({ id: "x", state: "ready" }))).toBe(true);
    expect(removable(modelOf({ id: "x", state: "ready", active: [TAGGER] }))).toBe(false);
    expect(removable(modelOf({ id: "x", state: "downloading" }))).toBe(false);
    expect(removable(modelOf({ id: "x" }))).toBe(false);
  });

  it("list a role's models, count those installed and add up their sizes", () => {
    const list = [
      modelOf({ id: "a", state: "ready", sizeBytes: 100 }),
      modelOf({ id: "b", roles: ["embedder:image"], sizeBytes: 50 }),
      packOf({ state: "ready", sizeBytes: 10 }),
    ];
    expect(modelsIn(list, "tagger:image").map((m) => m.id)).toEqual(["a"]);
    expect(countOf(list)).toEqual({ installed: 1, total: 2 });
    expect(usedBytes(list)).toBe(110);
  });
});
