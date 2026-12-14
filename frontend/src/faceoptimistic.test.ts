// An answer on the People page shown at once (faceoptimistic.ts): the faces
// answered move where the answer puts them before Go returns, the counts of
// the list follow, a group named down to too few leaves it, and a failed
// call puts back what was shown.

import { describe, expect, it, vi } from "vitest";
import type { FacePerson, FaceSet, FacesOverview, ShownFace } from "./api";
import type { Part } from "./faceparts";
import { startedApp } from "./test/app";
import { dupRow } from "./test/fakeDuplicates";
import { noFacesFound, setKey } from "./test/fakeFaces";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const NO = { file: 0, face: 0 };
const person: FaceSet = { kind: "person", tag: 7, group: NO };
const waiting: FaceSet = { kind: "waiting", tag: 7, group: NO };

/** A face of file id: confirmed for the person when said, else suggested, sure. */
const face = (id: number, said: boolean, number = 1): ShownFace => ({
  file: dupRow(id, `photo${id}.jpg`),
  number,
  box: { x: 0.3, y: 0.2, w: 0.2, h: 0.3 },
  width: 640,
  height: 480,
  tag: 7,
  score: said ? 0 : 0.9,
  said,
  sure: !said,
  like: 0,
  reason: "",
  drawn: false,
});

const part = (key: Part["key"], set: FaceSet, faces: ShownFace[], total = faces.length): Part => ({
  key,
  set,
  faces,
  total,
});

const mira = (faces: number, waits: number): FacePerson => ({
  tag: 7,
  name: "Mira Hoshi",
  byFace: true,
  faces,
  photos: faces,
  waiting: waits,
  face: null,
});

describe("the moves of an answer", () => {
  it("takes the faces confirmed out of Suggested and puts them in their place in Confirmed", async () => {
    const { partsAfter } = await import("./faceoptimistic");
    const list = [
      part("suggested", waiting, [face(5, false), face(15, false)]),
      part("confirmed", person, [face(1, true), face(10, true), face(20, true)]),
    ];
    const [suggested, confirmed] = partsAfter(list, { faces: [face(15, false)], said: "yes", tag: 7 });
    expect(suggested?.faces.map((f) => f.file.id)).toEqual([5]);
    expect(suggested?.total).toBe(1);
    expect(confirmed?.faces.map((f) => f.file.id)).toEqual([1, 10, 15, 20]);
    expect(confirmed?.faces[2]?.said).toBe(true);
    expect(confirmed?.total).toBe(4);
  });

  it("leaves a face past those read to Show more, and drops a face of the photo the pick took without an answer", async () => {
    const { confirmedWith } = await import("./faceoptimistic");
    const picked = { ...face(30, true, 2), said: false };
    const read = part("confirmed", person, [face(10, true), picked], 9);
    const got = confirmedWith(read, [face(30, false), face(99, false)]);
    expect(got.faces.map((f) => `${f.file.id}:${f.number}`)).toEqual(["10:1", "30:1"]);
    expect(got.total).toBe(10);
  });

  it("counts the person's faces and what waits, and a group named down to two leaves the list", async () => {
    const { overviewAfter } = await import("./faceoptimistic");
    const group: FaceSet = { kind: "group", tag: 0, group: { file: 40, face: 1 } };
    const row = { group: group.group, faces: 3, photos: 3, face: face(40, false), since: 0 };
    const o: FacesOverview = { ...noFacesFound(), people: [mira(2, 3)], waiting: 3, groups: [row], loose: 1 };
    const confirmed = overviewAfter(
      o,
      { faces: [face(5, false)], said: "yes", tag: 7 },
      part("suggested", waiting, []),
    );
    expect(confirmed.people[0]).toMatchObject({ faces: 3, waiting: 2 });
    expect(confirmed.waiting).toBe(2);
    const named = overviewAfter(o, { faces: [face(40, false)], said: "name", tag: 7 }, part("faces", group, []));
    expect(named.groups).toEqual([]);
    expect(named.loose).toBe(3);
    expect(named.people[0]?.faces).toBe(3);
  });
});

describe("an answer shown at once", () => {
  /** Mira with two confirmed and two suggested, the person shown. */
  async function shown() {
    const app = await startedApp();
    app.fake.faces.overview = { ...noFacesFound(), state: "ready", people: [mira(2, 2)], waiting: 2, faces: 4 };
    app.fake.faces.sets.set(setKey(waiting), [face(5, false), face(6, false)]);
    app.fake.faces.sets.set(setKey(person), [face(1, true), face(2, true)]);
    const parts = await import("./faceparts");
    const fv = await import("./faceview");
    const move = await import("./faceoptimistic");
    fv.overview.value = app.fake.faces.overview;
    await parts.show(person);
    return { app, parts, fv, move };
  }

  it("moves the faces before Go returns, and reads only the person's row after", async () => {
    const { app, parts, fv, move } = await shown();
    const from = parts.parts.value?.[0];
    let release = (): void => {};
    const call = (): Promise<number> => new Promise((done) => (release = () => done(7)));
    const answered = move.answerShown({ faces: [face(5, false)], said: "yes", tag: 7 }, from, call);
    expect(parts.lengths()).toEqual([1, 3]);
    expect(fv.overview.value?.people[0]).toMatchObject({ faces: 3, waiting: 1 });
    app.fake.faces.overview = { ...app.fake.faces.overview, people: [mira(3, 1)] };
    vi.mocked(app.api.facesOverview).mockClear();
    release();
    expect(await answered).toBe(true);
    expect(app.api.facesPeople).toHaveBeenCalledWith([7, 7]);
    expect(app.api.facesOverview).not.toHaveBeenCalled();
    expect(fv.overview.value?.people[0]).toMatchObject({ faces: 3, waiting: 1 });
  });

  it("puts back what was shown when the call fails, and says why", async () => {
    const { parts, fv, move } = await shown();
    const problem = await import("./problem");
    const from = parts.parts.value?.[0];
    const fails = (): Promise<number> => Promise.reject(new Error("gone"));
    expect(await move.answerShown({ faces: [face(5, false)], said: "no", tag: 7 }, from, fails)).toBe(false);
    expect(parts.lengths()).toEqual([2, 2]);
    expect(fv.overview.value?.people[0]).toMatchObject({ faces: 2, waiting: 2 });
    expect(problem.problem.value).not.toBeNull();
  });
});
