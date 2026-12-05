// Recognise by face in the tag's panel (boards 146 and 147) over a fake
// API: how a person tag stands in each of the board's states, in the
// sentences under the switch; the faces a tag is recognised by, a page at a
// time; Not this person.

import { describe, expect, it, vi } from "vitest";
import type { FaceScoring, Tag, TagFaceScoring, TagScoringState, UsedFace } from "./api";
import { freshApi } from "./test/app";
import { fileRow } from "./test/fakeApi";
import { noFaceScoring } from "./test/fakeModels";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const person = (over: Partial<Tag> = {}): Tag => ({
  id: 7,
  name: "Mira Hoshi",
  type: "person",
  series: [],
  characters: 0,
  otherNames: [],
  count: 11,
  suggested: 0,
  description: "",
  media: "any",
  byFace: true,
  links: [],
  aliases: [],
  ...over,
});

const scored = (over: Partial<TagFaceScoring> = {}): TagFaceScoring => ({
  tag: 7,
  state: "matching",
  pictures: 11,
  gave: 9,
  examples: 9,
  noFace: 0,
  several: 0,
  unclear: 0,
  pending: 0,
  negatives: 0,
  rule: "centroid",
  rulePositives: 9,
  ruleNegatives: 0,
  fittedMs: 1,
  due: false,
  ...over,
});

const state = (faces: Partial<FaceScoring & { due: number }>, tags: TagFaceScoring[] = []): TagScoringState => ({
  embedder: "siglip",
  minExamples: 5,
  tags: [],
  faces: { ...noFaceScoring(), detector: "yunet", recogniser: "sface", ...faces, tags },
});

const usedFace = (id: number): UsedFace => ({
  file: fileRow(id),
  number: 1,
  box: { x: 0.4, y: 0.2, w: 0.2, h: 0.3 },
  width: 800,
  height: 600,
  said: false,
});

describe("how a person tag recognised by face stands", () => {
  it("has no switch on a tag that is no person, and says what the switch does while it is off", async () => {
    await freshApi();
    const tf = await import("./tagfaces");
    expect(tf.standOf(person({ type: "character" }), state({}))).toBeNull();
    expect(tf.lines(person({ type: "character" }), state({}))).toEqual([]);
    expect(tf.standOf(person({ byFace: false }), state({}))).toBe("off");
    expect(tf.lines(person({ byFace: false }), state({}))).toEqual([
      "Photos with a face like the ones in this tag's pictures are suggested for it. Works on photos only.",
    ]);
  });

  it("says a face model is missing, or the image model the match runs beside", async () => {
    await freshApi();
    const tf = await import("./tagfaces");
    const missing = state({ recogniser: "" }, [scored({ state: "models" })]);
    expect(tf.standOf(person(), missing)).toBe("models");
    expect(tf.lines(person(), missing)[0]).toContain("not both in use yet");
    const noImage = state({}, [scored({ state: "models" })]);
    expect(tf.standOf(person(), noImage)).toBe("imageModel");
    expect(tf.lines(person(), noImage)[0]).toContain("image similarity model is not in use");
  });

  it("counts the photos looked at while they are found, of the whole once Go counts what is left", async () => {
    await freshApi();
    const tf = await import("./tagfaces");
    const mine = scored({ state: "finding", gave: 1, examples: 1, pending: 3, rule: "" });
    expect(tf.lines(person(), state({ looked: 12400 }, [mine]))).toEqual([
      "Faces looked for in 12,400 pictures so far. Matching starts on the ones done.",
      "3 pictures are still to be looked at.",
    ]);
    expect(tf.lines(person(), state({ looked: 12400, due: 19480 }, [mine]))[0]).toBe(
      "Faces looked for in 12,400 of 31,880 photos. Matching starts on the ones done.",
    );
  });

  it("asks for more photos while the faces are too few, and says why pictures gave none", async () => {
    await freshApi();
    const tf = await import("./tagfaces");
    const few = scored({ state: "few", pictures: 4, gave: 3, examples: 3, noFace: 1, rule: "" });
    expect(tf.lines(person(), state({}, [few]))).toEqual([
      "3 of your 4 pictures of Mira Hoshi have a face that counts.",
      "Confirm 2 more photos where the face is clear.",
      "1 picture has no face that counts.",
    ]);
    const none = scored({ state: "few", pictures: 0, gave: 0, examples: 0, rule: "" });
    expect(tf.lines(person(), state({}, [none]))).toEqual([
      "No picture is confirmed for Mira Hoshi yet. Confirm 5 photos where the face is clear.",
    ]);
  });

  it("says from how many faces it matches, and the picture where it is not clear which face is the person", async () => {
    await freshApi();
    const tf = await import("./tagfaces");
    expect(tf.lines(person(), state({}, [scored({ noFace: 2 })]))).toEqual([
      "Using 9 faces from your 11 pictures of Mira Hoshi.",
      "2 pictures have no face that counts.",
    ]);
    expect(tf.lines(person(), state({}, [scored({ unclear: 1, several: 2, due: true })]))).toEqual([
      "Using 9 faces from your 11 pictures of Mira Hoshi.",
      "2 pictures with several faces wait until the tag has more examples.",
      "In 1 picture with several faces it is not clear which is Mira Hoshi; it is left out.",
      "The rule is being fitted again.",
    ]);
  });

  it("stands as finding, with nothing to say, until the scoring is read after the switch", async () => {
    await freshApi();
    const tf = await import("./tagfaces");
    expect(tf.standOf(person(), state({}))).toBe("finding");
    expect(tf.lines(person(), state({}))).toEqual([]);
  });
});

describe("the faces a tag is recognised by", () => {
  const all = Array.from({ length: 120 }, (_, i) => usedFace(300 + i));
  const used = { pictures: 124, total: 120, faces: all, noFace: [501, 502], several: [], unclear: [503], pending: [] };

  it("reads the first page, then all of them", async () => {
    const { api, fake } = await freshApi();
    fake.faces.used.set(7, used);
    const tf = await import("./tagfaces");
    await tf.loadUsed(person());
    expect(tf.used.value?.data.faces).toHaveLength(tf.PAGE);
    expect(tf.leftOf(tf.used.value ?? { tag: 7, data: used })).toBe(70);
    expect(tf.used.value?.data.noFace).toEqual([501, 502]);
    await tf.showAll();
    expect(tf.used.value?.data.faces).toHaveLength(120);
    expect(api.facesUsed).toHaveBeenLastCalledWith(7, 0, 120);
    await tf.loadUsed(person());
    expect(tf.used.value?.data.faces).toHaveLength(120); // a read after a change keeps what was shown
  });

  it("reads nothing for a tag with the switch off", async () => {
    const { api, fake } = await freshApi();
    fake.faces.used.set(7, used);
    const tf = await import("./tagfaces");
    await tf.loadUsed(person());
    await tf.loadUsed(person({ byFace: false }));
    expect(tf.used.value).toBeNull();
    expect(api.facesUsed).toHaveBeenCalledTimes(1);
  });

  it("says a face is not the person, then reads the scoring and the faces again", async () => {
    const { api, fake } = await freshApi();
    fake.faces.used.set(7, used);
    const tf = await import("./tagfaces");
    await tf.loadUsed(person());
    const face = all[3] ?? usedFace(0);
    expect(await tf.notPerson(person(), face)).toBe(true);
    expect(api.setFace).toHaveBeenCalledWith(303, 7, face.box, "no");
    expect(api.tagScoring).toHaveBeenCalled();
    expect(api.facesUsed).toHaveBeenCalledTimes(2);
  });

  it("opens one picture in the viewer with the boxes on, and several as a view of their own", async () => {
    const { api } = await freshApi();
    const tf = await import("./tagfaces");
    const faces = await import("./faces");
    const tabs = await import("./tabs");
    await tf.openPictures([501, 502], { title: "Pictures with no face", body: "Why" });
    expect(api.rows).toHaveBeenCalledWith([501, 502]);
    expect(tabs.activeTab()?.kind).toBe("similar");
    expect(faces.boxesOn()).toBe(false);
    await tf.openPicture(503);
    expect(faces.boxesOn()).toBe(true);
    expect(api.savePanel).toHaveBeenCalledWith(expect.objectContaining({ faceBoxes: true }));
  });
});
