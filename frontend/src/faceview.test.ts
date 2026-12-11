// The Faces view's list (board 163): the kinds of the bar, the people by
// Wait first, the find that finds a person, the groups shown or hidden by
// the find's filter, and the kind shown first.

import { beforeEach, describe, expect, it, vi } from "vitest";
import type { FacesOverview, ShownFace } from "./api";
import { dupRow } from "./test/fakeDuplicates";
import { noFacesFound } from "./test/fakeFaces";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const fv = await import("./faceview");

const rep = { file: 10, face: 1 };
const big = { file: 20, face: 1 };
const hid = { file: 30, face: 1 };
const repFace: ShownFace = {
  file: dupRow(10, "photo10.jpg"),
  number: 1,
  box: { x: 0.3, y: 0.2, w: 0.2, h: 0.3 },
  width: 640,
  height: 480,
  tag: 0,
  score: 0,
  said: false,
  sure: false,
  like: 0,
  reason: "",
  drawn: false,
};

function view(): FacesOverview {
  return {
    ...noFacesFound(),
    state: "ready",
    faces: 9,
    people: [
      { tag: 8, name: "Kei Arima", byFace: true, faces: 2, photos: 2, waiting: 0, face: null },
      { tag: 7, name: "Mira Hoshi", byFace: true, faces: 3, photos: 3, waiting: 1, face: null },
      { tag: 9, name: "Aoi Tanaka", byFace: true, faces: 5, photos: 4, waiting: 0, face: null },
    ],
    groups: [
      { group: rep, faces: 3, photos: 3, face: repFace, since: 0 },
      { group: big, faces: 5, photos: 2, face: repFace, since: 0 },
    ],
    hidden: [{ group: hid, faces: 4, photos: 3, face: repFace, since: 1 }],
    loose: 2,
    small: 1,
  };
}

beforeEach(() => {
  fv.kind.value = "people";
  fv.find.value = "";
  fv.hiddenShown.value = false;
  fv.peopleSort.value = { key: "wait", dir: "descending" };
  fv.groupSort.value = { key: "faces", dir: "descending" };
});

const keys = (o: FacesOverview): string[] => fv.listSets(o).map((s) => `${s.kind}:${s.tag}:${s.group.file}`);

describe("the list of the Faces view", () => {
  it("lists the people by Wait, most first, then by name; a header sorts again", () => {
    expect(keys(view())).toEqual(["person:7:0", "person:9:0", "person:8:0"]);
    fv.peopleSort.value = { key: "faces", dir: "descending" };
    expect(keys(view())).toEqual(["person:9:0", "person:7:0", "person:8:0"]);
    fv.peopleSort.value = { key: "name", dir: "ascending" };
    expect(keys(view())).toEqual(["person:9:0", "person:8:0", "person:7:0"]);
  });

  it("lists the groups largest first, or those hidden under the filter Hidden", () => {
    fv.kind.value = "toname";
    expect(keys(view())).toEqual(["group:0:20", "group:0:10"]);
    fv.hiddenShown.value = true;
    expect(keys(view())).toEqual(["hidden:0:30"]);
  });

  it("lists the others of a count above 0, and counts them for the bar", () => {
    fv.kind.value = "others";
    expect(fv.listSets(view()).map((s) => s.kind)).toEqual(["loose", "small"]);
    expect(fv.othersCount(view())).toBe(3);
  });

  it("finds a person: the find shows the people it keeps", async () => {
    fv.kind.value = "toname";
    await fv.findText("kei");
    expect(fv.kind.value).toBe("people");
    expect(keys(view())).toEqual(["person:8:0"]);
  });

  it("shows first the people while one has faces waiting, else the groups", () => {
    expect(fv.firstKind(view())).toBe("people");
    const none = { ...view(), people: view().people.map((p) => ({ ...p, waiting: 0 })) };
    expect(fv.firstKind(none)).toBe("toname");
    expect(fv.firstKind(noFacesFound())).toBe("others");
  });

  it("knows the kind a set is listed under, and when it is gone", () => {
    expect(fv.kindOf(fv.setOf("waiting", 7))).toBe("people");
    expect(fv.kindOf(fv.setOf("hidden", 0, hid))).toBe("toname");
    expect(fv.kindOf(fv.setOf("unread"))).toBe("others");
    expect(fv.stillThere(view(), fv.setOf("group", 0, rep))).toBe(true);
    expect(fv.stillThere({ ...view(), groups: [] }, fv.setOf("group", 0, rep))).toBe(false);
  });
});

describe("the sidebar's count", () => {
  it("runs one count at a time, and one more after it for the asks meanwhile, so the last is current", async () => {
    const api = await import("./api");
    const { controlsOf } = await import("./test/fakeApi");
    const fake = controlsOf(api);
    const read = vi.mocked(api.facesOverview);
    read.mockClear();
    fake.faces.overview = view();
    const first = fv.recount();
    fake.faces.overview = { ...view(), groups: [] };
    const second = fv.recount();
    const third = fv.recount();
    expect(third).toBe(second);
    await Promise.all([first, second, third]);
    expect(read).toHaveBeenCalledTimes(2);
    expect(fv.count.value).toBe(0);
    await fv.recount();
    expect(read).toHaveBeenCalledTimes(3);
  });
});
