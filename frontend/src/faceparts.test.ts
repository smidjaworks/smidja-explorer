// The set chosen in the Faces view (faceparts.ts): a run of ticks by the
// keys, Show more under a part before the cursor's, the photo's faces after
// an answer, and the tab closed (trim): each part keeps its first page and the faces up to the cursor, so
// opened again the tab shows them at once, ticked as they were; Show more
// brings back the others as they were.

import { describe, expect, it, vi } from "vitest";
import type { FaceSet, FileFaces, ShownFace } from "./api";
import { startedApp } from "./test/app";
import { dupRow } from "./test/fakeDuplicates";
import { setKey } from "./test/fakeFaces";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const NO = { file: 0, face: 0 };
const person: FaceSet = { kind: "person", tag: 7, group: NO };

/** A face of file id under the person, suggested at a score when one is given: sure, so it starts ticked. */
const face = (id: number, score = 0): ShownFace => ({
  file: dupRow(id, `photo${id}.jpg`),
  number: 1,
  box: { x: 0.3, y: 0.2, w: 0.2, h: 0.3 },
  width: 640,
  height: 480,
  tag: 7,
  score,
  said: score === 0,
  sure: score >= 0.8,
  like: 0,
  reason: "",
  drawn: false,
});

/** The person with 500 faces suggested and 300 confirmed, the first page of each read, the fake and the module. */
async function firstPages() {
  const app = await startedApp();
  const ids = (from: number, n: number): number[] => Array.from({ length: n }, (_, i) => from + i);
  app.fake.faces.sets.set(
    setKey({ kind: "waiting", tag: 7, group: NO }),
    ids(10_000, 500).map((id) => face(id, 0.9)),
  );
  app.fake.faces.sets.set(
    setKey(person),
    ids(20_000, 300).map((id) => face(id)),
  );
  const fp = await import("./faceparts");
  await fp.show(person);
  return { ...app, fp };
}

/** The same with every page read. */
async function shown() {
  const { fp } = await firstPages();
  await fp.more("suggested");
  await fp.more("suggested");
  await fp.more("confirmed");
  expect(fp.lengths()).toEqual([500, 300]);
  return fp;
}

describe("the cursor and the ticks", () => {
  it("give the faces passed with Shift and the arrows the tick of the face ticked last (ADR 0060)", async () => {
    const { fp } = await firstPages();
    const start = fp.startOf("confirmed");
    fp.toggleTick(start + 2);
    fp.moveTo(start + 4); // not ticked
    fp.move("ArrowRight", true);
    expect(fp.tickedIn(fp.parts.value?.[1]).map((f) => f.file.id)).toEqual([20_002, 20_004, 20_005]);
    fp.moveTo(10); // in the other part the run starts at the cursor: ticked
    fp.move("ArrowRight", true);
    expect(fp.tickedIn(fp.parts.value?.[0])).toHaveLength(fp.PAGE);
  });

  it("stay on their faces when Show more adds to the part before", async () => {
    const { fp } = await firstPages();
    const start = fp.startOf("confirmed");
    fp.toggleTick(start + 1);
    fp.moveTo(start + 3);
    const under = fp.faceAt(fp.cursor.value);
    await fp.more("suggested");
    expect(fp.faceAt(fp.cursor.value)).toBe(under);
    expect(fp.cursorPart()?.key).toBe("confirmed");
    fp.tickRun(fp.cursor.value);
    expect(fp.tickedIn(fp.parts.value?.[1]).map((f) => f.file.id)).toEqual([20_001, 20_002, 20_003]);
    const at = fp.cursor.value;
    await fp.more("confirmed"); // the part of the cursor grows after it
    expect(fp.cursor.value).toBe(at);
  });
});

describe("the faces of the photo under the cursor", () => {
  it("are read again after an answer, and show until they come", async () => {
    const { api, fp } = await firstPages();
    const photo = (state: FileFaces["state"]): FileFaces => ({
      state,
      reason: "",
      detector: "",
      recogniser: "",
      width: 640,
      height: 480,
      faces: [],
      notFaces: [],
      notFacesMs: [],
    });
    api.fileFaces.mockResolvedValueOnce(photo("waiting"));
    fp.moveTo(1);
    await vi.waitFor(() => expect(fp.photo.value?.faces.state).toBe("waiting"));
    api.fileFaces.mockResolvedValueOnce(photo("ready"));
    await fp.read(person, true);
    expect(fp.photo.value?.file).toBe(10_001);
    await vi.waitFor(() => expect(fp.photo.value?.faces.state).toBe("ready"));
  });
});

describe("a closed tab of the Faces view", () => {
  it("keeps the first page of each part and the faces up to the cursor, so opened again it shows them at once", async () => {
    const fp = await shown();
    fp.moveTo(fp.startOf("confirmed") + 250);
    const under = fp.faceAt(fp.cursor.value);
    fp.trim();
    expect(fp.lengths()).toEqual([fp.PAGE, 251]);
    expect(fp.faceAt(fp.cursor.value)).toBe(under);
    const again = fp.read(person, true);
    expect(fp.lengths()).toEqual([fp.PAGE, 251]);
    await again;
    expect(fp.lengths()).toEqual([fp.PAGE, 251]);
    expect(fp.faceAt(fp.cursor.value)?.file.id).toBe(under?.file.id);
    expect(fp.tickedIn(fp.parts.value?.[0])).toHaveLength(fp.PAGE);
    await fp.more("suggested");
    expect(fp.tickedIn(fp.parts.value?.[0])).toHaveLength(2 * fp.PAGE); // ticked as they start, as they were
  });

  it("keeps a part whole while a face past its first page is ticked otherwise than it starts", async () => {
    const fp = await shown();
    fp.toggleTick(450); // a suggested face, sure, unticked by the owner
    fp.toggleTick(100);
    fp.toggleTick(100); // as it was, and where a run starts
    fp.moveTo(0);
    fp.trim();
    expect(fp.lengths()).toEqual([500, fp.PAGE]);
    expect(fp.ticks.value.has(fp.keyOf(fp.faceAt(450) ?? face(0)))).toBe(false);
  });
});
