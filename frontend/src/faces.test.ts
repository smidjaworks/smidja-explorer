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
  drawn: false,
  byBox: false,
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
  notFaces: [],
  notFacesMs: [],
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
    f.openMenu(face(1, { counts: false }), { x: 1, y: 1 }); // a face that cannot be read has a menu too: Not a face (board 156)
    expect(f.menu.value).toEqual({ face: 1, at: { x: 1, y: 1 } });
    f.closeMenu();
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

  it("says why when P turns the boxes on and no face is looked for, each time, the setting changed all the same (board 183)", async () => {
    const { fake } = await freshApi();
    const f = await import("./faces");
    const notice = await import("./notice");
    const { offersOf } = await import("./noticetext");
    fake.faces.files.set(260, { ...ready([]), state: "off" });
    f.read(260);
    await vi.waitFor(() => expect(f.shown.value?.data.state).toBe("off"));
    f.toggleBoxes();
    expect(f.boxesOn()).toBe(true);
    const off = notice.notice.value;
    expect(off).toMatchObject({ kind: "hint", hint: "facesOff" });
    if (off) expect(offersOf(off).map((o) => o.act.id)).toEqual(["openPeople"]);
    notice.dismiss();
    f.toggleBoxes(); // off: nothing to say
    expect(notice.notice.value).toBeNull();
    fake.faces.files.set(261, { ...ready([]), state: "not_photo" });
    f.read(261);
    await vi.waitFor(() => expect(f.shown.value?.data.state).toBe("not_photo"));
    f.toggleBoxes();
    const art = notice.notice.value;
    expect(art).toMatchObject({ kind: "hint", hint: "facesNotPhoto" });
    if (art) expect(offersOf(art)).toEqual([]);
    notice.dismiss();
    f.toggleBoxes();
    fake.faces.files.set(262, ready([face(1)]));
    f.read(262);
    await vi.waitFor(() => expect(f.facesOf(262)).toHaveLength(1));
    f.toggleBoxes();
    expect(notice.notice.value).toBeNull();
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

describe("not a face, and a face drawn (board 156)", () => {
  it("marks a face not a face, lists its box by Show, and takes it back", async () => {
    const { api, fake } = await freshApi();
    const f = await import("./faces");
    fake.faces.files.set(260, ready([face(1), face(2)]));
    f.read(260);
    await vi.waitFor(() => expect(f.facesOf(260)).toHaveLength(2));
    expect(await f.markNotFace(260, face(1))).toBe(true);
    expect(api.notFace).toHaveBeenCalledWith(260, face(1).box);
    expect(f.facesOf(260).map((x) => x.number)).toEqual([2]);
    expect(f.notFacesOf(260)).toEqual([face(1).box]);
    f.toggleNotListed();
    expect(f.notListed.value).toBe(true);
    expect(await f.markIsFace(260, face(1).box)).toBe(true);
    expect(f.facesOf(260).map((x) => x.number)).toEqual([1, 2]);
    expect(f.notFacesOf(260)).toEqual([]);
  });

  it("draws a face in three steps: the crosshair, the drag, the menu on letting go", async () => {
    const { api, fake } = await freshApi();
    const f = await import("./faces");
    fake.faces.files.set(260, ready([]));
    f.read(260);
    await vi.waitFor(() => expect(f.canDraw()).toBe(true));
    f.toggleDrawing();
    expect(f.drawing.value).toBe("on");
    expect(f.boxesDrawn()).toBe(true);
    f.pressAt({ x: 0.2, y: 0.2 });
    f.dragTo({ x: 0.4, y: 0.5 });
    expect(f.drawing.value).toEqual({ from: { x: 0.2, y: 0.2 }, to: { x: 0.4, y: 0.5 } });
    const box = { x: 0.2, y: 0.2, w: 0.2, h: 0.3 };
    expect(await f.letGo(260, box, { x: 50, y: 60 })).toBe(true);
    expect(api.drawFace).toHaveBeenCalledWith(260, box);
    expect(f.drawing.value).toBeNull();
    expect(f.facesOf(260)[0]?.drawn).toBe(true);
    expect(f.menu.value).toEqual({ face: 1, at: { x: 50, y: 60 } });
    expect(f.justDrawn.value).toBe(1);
    const drawn = f.facesOf(260)[0];
    if (!drawn) throw new Error("no face drawn");
    expect(await f.removeDrawn(260, drawn)).toBe(true);
    expect(f.facesOf(260)).toEqual([]);
  });

  it("takes no box smaller than the models read, says so, and goes on drawing", async () => {
    const { api, fake } = await freshApi();
    const f = await import("./faces");
    fake.faces.files.set(260, ready([]));
    f.read(260);
    await vi.waitFor(() => expect(f.canDraw()).toBe(true));
    f.toggleDrawing();
    f.pressAt({ x: 0.2, y: 0.2 });
    expect(await f.letGo(260, { x: 0.2, y: 0.2, w: 0.04, h: 0.3 }, { x: 0, y: 0 })).toBe(false); // 32 px of 800
    expect(api.drawFace).not.toHaveBeenCalled();
    expect(f.drawing.value).toBe("on");
    expect(f.drawNote.value).toBe(true);
    f.stopDrawing();
    expect(f.drawing.value).toBeNull();
    expect(f.drawNote.value).toBe(false);
  });
});
