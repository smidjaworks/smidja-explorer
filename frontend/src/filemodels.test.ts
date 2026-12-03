// "Taggers on this file" (boards 39 and 48) and the models' names over a
// fake API: read with the file, again when its tags change; the names from
// the catalogue, the ID while one is not known.

import { describe, expect, it, vi } from "vitest";
import type { ModelOnFile } from "./api";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const model = (role: string, state: string, more: Partial<ModelOnFile> = {}): ModelOnFile => ({
  role,
  model: role === "tagger:image:photo" && state === "not_present" ? "" : `${role}-model`,
  state,
  readMs: 0,
  tags: 0,
  why: "",
  folder: "",
  score: 0,
  min: 0,
  held: "",
  ...more,
});

describe("the models on a file", () => {
  it("reads them with the file, again when its tags change, and forgets them when the viewer closes", async () => {
    const { api, fake } = await freshApi();
    fake.models.onFile.set(201, [model("tagger:image", "read", { tags: 31 })]);
    const fm = await import("./filemodels");
    await fm.read(201);
    expect(fm.shown.value).toEqual({ file: 201, models: [model("tagger:image", "read", { tags: 31 })] });
    fm.tagsChanged([202], false);
    expect(api.fileModels).toHaveBeenCalledTimes(1);
    fm.tagsChanged([201], false);
    expect(api.fileModels).toHaveBeenCalledTimes(2);
    fm.forget();
    expect(fm.shown.value).toBeNull();
  });

  it("drops an answer that comes after the viewer closed", async () => {
    const { api, fake } = await freshApi();
    fake.models.onFile.set(201, [model("tagger:image", "read", { tags: 31 })]);
    const fm = await import("./filemodels");
    let answer: (m: ModelOnFile[]) => void = () => undefined;
    api.fileModels.mockImplementationOnce(() => new Promise((resolve) => (answer = resolve)));
    const reading = fm.read(201);
    fm.forget();
    answer([model("tagger:image", "read")]);
    await reading;
    expect(fm.shown.value).toBeNull();
    fm.tagsChanged([], true);
    expect(api.fileModels).toHaveBeenCalledTimes(1);
  });

  it("tells whether the photo tagger would read a photo it has no model for", async () => {
    await freshApi();
    const fm = await import("./filemodels");
    const missing = (over: Partial<ModelOnFile>) => model("tagger:image:photo", "not_present", over);
    expect(fm.conditional(missing({}))).toBe(true);
    expect(fm.wouldRead(missing({ why: "confirmed" }))).toBe(true);
    expect(fm.wouldRead(missing({ why: "folder_always" }))).toBe(true);
    expect(fm.wouldRead(missing({ why: "score", score: 0.84, min: 0.5 }))).toBe(true);
    expect(fm.wouldRead(missing({ why: "score", score: 0.12, min: 0.5 }))).toBe(false);
    expect(fm.wouldRead(missing({ why: "rejected" }))).toBe(false);
    expect(fm.wouldRead(missing({ why: "" }))).toBe(false);
  });
});

describe("the models' names", () => {
  it("names a model by its catalogue entry, and by its ID until the names are read", async () => {
    const { api } = await freshApi();
    const names = await import("./modelnames");
    expect(names.nameOf("pixai-v0.9")).toBe("pixai-v0.9");
    await vi.waitFor(() => expect(names.nameOf("pixai-v0.9")).toBe("PixAI tagger v0.9"));
    expect(names.nameOf("unknown")).toBe("unknown");
    expect(names.nameOf("unknown")).toBe("unknown");
    await vi.waitFor(() => expect(api.modelNames).toHaveBeenCalledTimes(2)); // read again once for the new ID, not twice
  });
});
