// A person tag in a list (board 146, section 6) over a fake API: one face
// of each tag recognised by face, what waits for it in Review found by
// face, and Review opened on it.

import { describe, expect, it, vi } from "vitest";
import type { UsedFace } from "./api";
import { freshApi } from "./test/app";
import { fileRow } from "./test/fakeApi";
import { reviewGroup } from "./test/fakeReview";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const usedFace = (id: number): UsedFace => ({
  file: { ...fileRow(id), thumbV: "v1" },
  number: 1,
  box: { x: 0.4, y: 0.2, w: 0.2, h: 0.3 },
  width: 800,
  height: 600,
  said: false,
});

/** Mira, recognised by face with one face used, and Jun, a person with the switch off. */
async function people() {
  const { api, fake } = await freshApi();
  const mira = await api.createTag("person", "Mira Hoshi");
  await api.createTag("person", "Jun Park");
  await api.setTagByFace(mira.id, true);
  fake.faces.used.set(mira.id, {
    pictures: 1,
    total: 1,
    faces: [usedFace(101)],
    noFace: [],
    several: [],
    unclear: [],
    pending: [],
  });
  const pf = await import("./personfaces");
  return { api, fake, pf, mira: mira.id, tags: await api.tags() };
}

describe("a person tag's face and what waits for it", () => {
  it("reads one face of each tag recognised by face, and none of a tag with the switch off", async () => {
    const { api, pf, mira, tags } = await people();
    const faces = await import("./faces");
    await pf.loadFaces(faces.people(tags));
    expect(api.facesUsed).toHaveBeenCalledTimes(1);
    expect(api.facesUsed).toHaveBeenCalledWith(mira, 0, 1);
    expect(pf.faceOf.value.get(mira)?.file.id).toBe(101);
    await pf.loadFaces([]);
    expect(pf.faceOf.value.size).toBe(0);
  });

  it("counts the pictures found by face that wait in Review, suggested and not sure", async () => {
    const { api, fake, pf, mira, tags } = await people();
    const faces = await import("./faces");
    fake.review.groups.set("suggested", [
      reviewGroup("suggested", `,${mira},`, { tags: [mira], type: "person", files: 12 }),
    ]);
    fake.review.groups.set("unsure", [reviewGroup("unsure", `,${mira},`, { tags: [mira], type: "person", files: 3 })]);
    await pf.loadWaiting(faces.people(tags));
    expect(api.reviewGroups).toHaveBeenCalledWith(
      "suggested",
      0,
      500,
      expect.objectContaining({ from: "face", type: "person" }),
    );
    expect(pf.waitingFor(mira)).toBe(15);
    expect(pf.waitingFor(999)).toBe(0);
  });

  it("opens Review on the tag's group, Found from set to the face model", async () => {
    const { pf, mira } = await people();
    const review = await import("./review");
    const tabs = await import("./tabs");
    pf.waiting.value = new Map([[mira, { suggested: 0, unsure: 2 }]]);
    pf.openWaiting(mira);
    expect(review.kind.value).toBe("unsure");
    expect(review.chosen.value).toBe(`,${mira},`);
    expect(review.tagList.filters.value.from).toBe("face");
    expect(tabs.activeTab()?.kind).toBe("review");
  });
});
