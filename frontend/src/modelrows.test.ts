// How a model's state reads on the Models tab (boards 9 and 87): the word,
// the colour, the button, the bar, what a role lists, files got by hand,
// and the sections by purpose with their status.

import { describe, expect, it } from "vitest";
import {
  actionOf,
  countOf,
  detailValue,
  lookOf,
  modelsIn,
  percentOf,
  primaryOf,
  removable,
  roleRows,
  rolesShown,
  sectionLook,
  SECTIONS,
  sectionsOf,
  stateOf,
  textModelMissing,
  usedBytes,
  type Section,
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
    for (const [m, look] of cases) expect(lookOf(modelOf({ id: "x", ...m }), TAGGER)).toBe(look);
  });

  it("is waiting while queued behind another, and the pack is tried rather than checked", () => {
    expect(lookOf(modelOf({ id: "x", state: "queued" }), TAGGER)).toBe("waiting");
    expect(lookOf(packOf({ state: "checking" }), null)).toBe("trying");
    expect(lookOf(packOf({ state: "failed", detail: "pack_file:cudnn64_9.dll" }), null)).toBe("packFile");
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

describe("a role's rows (board 99)", () => {
  it("show the active model and one under way first, the rest folded; every choice with none active", () => {
    const active = modelOf({ id: "a", state: "ready", active: [TAGGER] });
    const busy = modelOf({ id: "b", state: "downloading" });
    const idle = modelOf({ id: "c" });
    const ids = (rows: { shown: { id: string }[]; others: { id: string }[] }) => [
      rows.shown.map((m) => m.id),
      rows.others.map((m) => m.id),
    ];
    expect(ids(roleRows([idle, active, busy], TAGGER))).toEqual([["a", "b"], ["c"]]);
    expect(ids(roleRows([idle, busy], TAGGER))).toEqual([["c", "b"], []]);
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

describe("files got by hand (board 87)", () => {
  const inPlace = (m: Partial<Parameters<typeof modelOf>[0]>) => modelOf({ id: "x", ...m });

  it("read by what of them is in place, by size, and a file in the way first", () => {
    expect(lookOf(inPlace({ inPlace: "all" }), TAGGER)).toBe("filesInPlace");
    expect(lookOf(inPlace({ inPlace: "some" }), TAGGER)).toBe("someInPlace");
    expect(lookOf(inPlace({ inPlace: "all", inTheWay: "model.onnx" }), TAGGER)).toBe("blocked");
    expect(lookOf(inPlace({ state: "downloading", detail: "in_place" }), TAGGER)).toBe("takingInPlace");
    expect(stateOf("blocked")).toBe("failed");
    expect(stateOf("takingInPlace")).toBe("checking");
    expect(percentOf(inPlace({ state: "downloading", detail: "in_place", done: 0, total: 100 }))).toBe(100);
  });

  it("offer Accept as the one primary button, else the download of a role's recommended model while it has none", () => {
    const m = inPlace({ inPlace: "all" });
    const recommended = inPlace({ default: true });
    const active = modelOf({ id: "y", state: "ready", active: [TAGGER] });
    expect(actionOf("filesInPlace", m)).toBe("accept");
    expect(actionOf("someInPlace", m)).toBe("download");
    expect(actionOf("blocked", m)).toBe("showFiles");
    expect(primaryOf("accept", m, TAGGER, [m, active])).toBe(true);
    expect(primaryOf("download", recommended, TAGGER, [recommended])).toBe(true);
    expect(primaryOf("download", recommended, TAGGER, [recommended, active])).toBe(false);
    expect(primaryOf("download", inPlace({}), TAGGER, [])).toBe(false);
  });
});

describe("the sections by purpose (board 87)", () => {
  const finding: Section = { id: "finding", roles: ["embedder:image"] };
  const tagging: Section = { id: "tagging", roles: ["tagger:image", "tagger:image:photo"] };
  const describing: Section = { id: "describing", roles: ["captioner:image"] };
  const meaning: Section = { id: "meaning", roles: ["embedder:text"] };
  const embedder = (m: Partial<Parameters<typeof modelOf>[0]>) => modelOf({ id: "e", roles: ["embedder:image"], ...m });

  it("come in the owner's order, those with models to offer and Describing pictures always (boards 87, 99)", () => {
    const faces: Section = { id: "faces", roles: ["detector:face", "recogniser:face"] };
    expect(SECTIONS).toEqual([finding, tagging, describing, meaning, faces]);
    const recogniser = modelOf({ id: "f", roles: ["recogniser:face"] });
    expect(sectionsOf([embedder({}), recogniser]).map((s) => s.id)).toEqual(["finding", "describing", "faces"]);
    expect(rolesShown([recogniser], faces)).toEqual(["recogniser:face"]);
    expect(sectionsOf([modelOf({ id: "t" }), packOf()]).map((s) => s.id)).toEqual(["tagging", "describing"]);
    const text = modelOf({ id: "q", roles: ["embedder:text"] });
    expect(sectionsOf([embedder({}), text]).map((s) => s.id)).toEqual(["finding", "describing", "meaning"]);
  });
});

describe("the text model missing (boards 96, 99)", () => {
  const captioner = modelOf({ id: "c", roles: ["captioner:image"], state: "ready", active: ["captioner:image"] });
  const text = (m: Partial<Parameters<typeof modelOf>[0]> = {}) =>
    modelOf({ id: "q", roles: ["embedder:text"], default: true, ...m });

  it("is the recommended text model while a description model is active and no text model is", () => {
    expect(textModelMissing([captioner, modelOf({ id: "o", roles: ["embedder:text"] }), text()])?.id).toBe("q");
    expect(textModelMissing([captioner, text({ state: "downloading" })])?.id).toBe("q");
  });

  it("is nothing without an active description model, with a text model active or switching, or none offered", () => {
    expect(textModelMissing([text()])).toBeNull();
    expect(textModelMissing([captioner, text({ state: "ready", active: ["embedder:text"] })])).toBeNull();
    expect(textModelMissing([captioner, text({ state: "ready", pending: ["embedder:text"] })])).toBeNull();
    expect(textModelMissing([captioner, text({ supported: false, served: true })])).toBeNull();
    expect(textModelMissing([captioner])).toBeNull();
  });
});

describe("the sections' looks (board 87)", () => {
  const finding: Section = { id: "finding", roles: ["embedder:image"] };
  const tagging: Section = { id: "tagging", roles: ["tagger:image", "tagger:image:photo"] };
  const describing: Section = { id: "describing", roles: ["captioner:image"] };
  const embedder = (m: Partial<Parameters<typeof modelOf>[0]>) => modelOf({ id: "e", roles: ["embedder:image"], ...m });

  it("list the roles with models, and the description model's always, which says none is offered", () => {
    const image = modelOf({ id: "e", roles: ["embedder:image"] });
    expect(rolesShown([image], finding)).toEqual(["embedder:image"]);
    expect(rolesShown([image], describing)).toEqual(["captioner:image"]);
  });

  it("read a model the server runs as not offered yet, any other unsupported one as needing a newer app", () => {
    expect(lookOf(modelOf({ id: "q", supported: false, served: true }), null)).toBe("notOffered");
    expect(lookOf(modelOf({ id: "o", supported: false }), null)).toBe("unsupported");
  });

  it("are on while a model of theirs is active, saying what downloads meanwhile", () => {
    const active = modelOf({ id: "a", name: "PixAI", state: "ready", active: [TAGGER] });
    const joy = modelOf({ id: "j", name: "JoyTag", roles: ["tagger:image:photo"], state: "downloading" });
    expect(sectionLook([active], tagging)).toEqual({ kind: "on", names: ["PixAI"], downloading: "" });
    expect(sectionLook([active, joy], tagging)).toEqual({ kind: "on", names: ["PixAI"], downloading: "JoyTag" });
  });

  it("are downloading, off, or need a model when the active one fails", () => {
    expect(sectionLook([embedder({ name: "SigLIP", state: "queued" })], finding)).toEqual({
      kind: "downloading",
      name: "SigLIP",
    });
    expect(sectionLook([embedder({})], finding)).toEqual({ kind: "off" });
    const failed = embedder({ name: "SigLIP", state: "failed_check", active: ["embedder:image"] });
    expect(sectionLook([failed], finding)).toEqual({ kind: "failed", name: "SigLIP", test: true });
  });
});
