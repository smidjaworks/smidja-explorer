// The set chosen in the Faces view when its tab is closed (faceparts.ts,
// trim): each part keeps its first page and the faces up to the cursor, so
// opened again the tab shows them at once, ticked as they were; Show more
// brings back the others as they were.

import { describe, expect, it, vi } from "vitest";
import type { FaceSet, ShownFace } from "./api";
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

/** The person with 500 faces suggested and 300 confirmed, every page of them read, and the module. */
async function shown() {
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
  await fp.more("suggested");
  await fp.more("suggested");
  await fp.more("confirmed");
  expect(fp.lengths()).toEqual([500, 300]);
  return fp;
}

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
