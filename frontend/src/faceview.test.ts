// The Faces view's list (board 151): the sets in the list's order under
// each part, the one shown first, and a set gone after a read.

import { beforeEach, describe, expect, it, vi } from "vitest";
import type { FacesOverview, ShownFace } from "./api";
import { dupRow } from "./test/fakeDuplicates";
import { noFacesFound } from "./test/fakeFaces";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const fv = await import("./faceview");

const rep = { file: 10, face: 1 };
const repFace: ShownFace = {
  file: dupRow(10, "photo10.jpg"),
  number: 1,
  box: { x: 0.3, y: 0.2, w: 0.2, h: 0.3 },
  width: 640,
  height: 480,
  tag: 0,
  score: 0,
  said: false,
  reason: "",
};

function view(): FacesOverview {
  return {
    ...noFacesFound(),
    state: "ready",
    faces: 9,
    people: [
      { tag: 7, name: "Mira Hoshi", faces: 3, waiting: 1, face: null },
      { tag: 8, name: "Kei Arima", faces: 2, waiting: 0, face: null },
    ],
    groups: [{ group: rep, faces: 3, photos: 3, face: repFace }],
    waiting: 1,
    loose: 2,
    small: 1,
  };
}

beforeEach(() => {
  fv.filter.value = "all";
  fv.find.value = "";
});

describe("the list of the Faces view", () => {
  it("holds what waits, the people, the groups and the others, in that order", () => {
    expect(fv.listSets(view()).map((s) => `${s.kind}:${s.tag}`)).toEqual([
      "waiting:0",
      "person:7",
      "person:8",
      "group:0",
      "loose:0",
      "small:0",
    ]);
  });

  it("keeps one part under each filter, and the people the find holds", () => {
    fv.filter.value = "toname";
    expect(fv.listSets(view()).map((s) => s.kind)).toEqual(["group", "loose"]);
    fv.filter.value = "unread";
    expect(fv.listSets(view()).map((s) => s.kind)).toEqual(["small"]);
    fv.filter.value = "all";
    fv.find.value = "kei";
    expect(fv.listSets(view()).map((s) => `${s.kind}:${s.tag}`)).toEqual(["person:8"]);
  });

  it("shows the largest group first, and knows when a set is gone", () => {
    const first = fv.firstSet(view());
    expect(first).toEqual(fv.setOf("group", 0, rep));
    expect(fv.stillThere({ ...view(), groups: [] }, fv.setOf("group", 0, rep))).toBe(false);
    expect(fv.stillThere(view(), fv.setOf("person", 8))).toBe(true);
    expect(fv.firstSet(noFacesFound())).toBeNull();
  });
});
