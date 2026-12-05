// The faces of the picture shown (board 147) over a fake API: who a face
// is, the read that follows the file and the work, the boxes' switch, and
// the answers.

import { describe, expect, it, vi } from "vitest";
import type { FileFace, FileFaces } from "./api";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const face = (number: number, over: Partial<FileFace> = {}): FileFace => ({
  number,
  box: { x: 0.1 * number, y: 0.2, w: 0.08, h: 0.1 },
  score: 0.9,
  counts: true,
  read: true,
  failed: false,
  taken: 0,
  suggested: 0,
  suggestedScore: 0,
  answers: [],
  ...over,
});

const ready = (faces: FileFace[]): FileFaces => ({
  state: "ready",
  reason: "",
  detector: "yunet",
  recogniser: "sface",
  width: 800,
  height: 600,
  faces,
});

describe("who a face is", () => {
  it("is the owner's answer before the suggestion, no one, or not to be read", async () => {
    await freshApi();
    const f = await import("./faces");
    const yes = { tag: 7, answer: "yes" as const, box: face(1).box };
    expect(f.whoIs(face(1, { answers: [yes], suggested: 9, suggestedScore: 0.9 }))).toEqual({ look: "yours", tag: 7 });
    expect(f.whoIs(face(1, { suggested: 9, suggestedScore: 0.84 }))).toEqual({
      look: "suggested",
      tag: 9,
      score: 0.84,
    });
    expect(f.whoIs(face(1))).toEqual({ look: "none" });
    expect(f.whoIs(face(1, { counts: false }))).toEqual({ look: "unread" });
    expect(f.whoIs({ ...face(1), failed: true })).toEqual({ look: "unread" });
    const no = { tag: 9, answer: "no" as const, box: face(1).box };
    expect(f.whoIs(face(1, { answers: [no], suggested: 9, suggestedScore: 0.84 }))).toEqual({ look: "none" });
  });

  it("is the person the picture's tag takes the face for, after the owner's answer and before a suggestion", async () => {
    await freshApi();
    const f = await import("./faces");
    expect(f.whoIs(face(1, { taken: 7 }))).toEqual({ look: "taken", tag: 7 });
    expect(f.whoIs(face(1, { taken: 7, suggested: 7, suggestedScore: 0.9 }))).toEqual({ look: "taken", tag: 7 });
    expect(f.whoIs(face(1, { taken: 7, suggested: 9, suggestedScore: 0.9 }))).toEqual({ look: "taken", tag: 7 });
    const yes = { tag: 9, answer: "yes" as const, box: face(1).box };
    expect(f.whoIs(face(1, { answers: [yes], taken: 7 }))).toEqual({ look: "yours", tag: 9 });
    const no = { tag: 7, answer: "no" as const, box: face(1).box };
    expect(f.whoIs(face(1, { answers: [no], taken: 7 }))).toEqual({ look: "none" });
    expect(f.whoIs(face(1, { counts: false, taken: 7 }))).toEqual({ look: "unread" });
  });

  it("offers the persons recognised by face, by name", async () => {
    const { api } = await freshApi();
    const f = await import("./faces");
    const zed = await api.createTag("person", "Zed");
    const ada = await api.createTag("person", "Ada");
    await api.createTag("person", "Off");
    await api.setTagByFace(zed.id, true);
    await api.setTagByFace(ada.id, true);
    expect(f.people(await api.tags()).map((p) => p.name)).toEqual(["Ada", "Zed"]);
  });
});

describe("the faces of the file shown", () => {
  it("are read for the file, again when its tags change, and again while it waits and the work moves", async () => {
    const { api, fake } = await freshApi();
    const f = await import("./faces");
    fake.faces.files.set(260, { ...ready([]), state: "waiting" });
    f.read(260);
    await vi.waitFor(() => expect(f.shown.value?.data.state).toBe("waiting"));
    expect(f.facesOf(260)).toEqual([]);
    fake.faces.files.set(260, ready([face(1)]));
    f.workMoved();
    await vi.waitFor(() => expect(f.facesOf(260)).toHaveLength(1));
    f.workMoved(); // a picture that is ready is not asked again
    f.tagsChanged([12], false);
    expect(api.fileFaces).toHaveBeenCalledTimes(2);
    f.tagsChanged([260], false);
    expect(api.fileFaces).toHaveBeenCalledTimes(3);
    f.forget();
    expect(f.shown.value).toBeNull();
  });

  it("draws the boxes while the switch is on, a row is pointed at, or a menu is open", async () => {
    const { api } = await freshApi();
    const f = await import("./faces");
    expect(f.boxesDrawn()).toBe(false);
    f.pointed.value = 2;
    expect(f.boxesDrawn()).toBe(true);
    f.pointed.value = null;
    f.openMenu(face(1, { counts: false }), { x: 1, y: 1 }); // a face that cannot be read has no menu
    expect(f.menu.value).toBeNull();
    f.openMenu(face(1), { x: 1, y: 1 });
    expect(f.boxesDrawn()).toBe(true);
    f.startNaming(1);
    expect(f.menu.value).toBeNull();
    expect(f.naming.value).toBe(1);
    f.stopNaming();
    f.toggleBoxes();
    expect(f.boxesOn()).toBe(true);
    expect(api.savePanel).toHaveBeenCalledWith(expect.objectContaining({ faceBoxes: true }));
  });

  it("says a face is a person, that it is not, and takes the answer back by its own box", async () => {
    const { api, fake } = await freshApi();
    const f = await import("./faces");
    fake.faces.files.set(260, ready([face(1)]));
    f.read(260);
    await vi.waitFor(() => expect(f.facesOf(260)).toHaveLength(1));
    expect(await f.say(260, face(1), 7, "yes")).toBe(true);
    expect(api.setFace).toHaveBeenCalledWith(260, 7, face(1).box, "yes");
    const said = f.facesOf(260)[0]?.answers[0];
    expect(said).toEqual({ tag: 7, answer: "yes", box: face(1).box });
    expect(api.tagScoring).toHaveBeenCalled();
    if (said) await f.takeBack(260, said);
    expect(api.clearFace).toHaveBeenCalledWith(260, 7, face(1).box);
    expect(f.facesOf(260)[0]?.answers).toEqual([]);
  });

  it("names a face a person already there without making a tag, switching Recognise by face on when it is off", async () => {
    const { api, fake } = await freshApi();
    const f = await import("./faces");
    const ada = await api.createTag("person", "Ada");
    fake.faces.files.set(260, ready([face(1)]));
    f.read(260);
    await vi.waitFor(() => expect(f.facesOf(260)).toHaveLength(1));
    api.createTag.mockClear();
    await f.name(260, face(1), ada);
    expect(api.createTag).not.toHaveBeenCalled();
    expect(api.setTagByFace).toHaveBeenCalledWith(ada.id, true);
    expect(api.setFace).toHaveBeenCalledWith(260, ada.id, face(1).box, "yes");
  });
});
