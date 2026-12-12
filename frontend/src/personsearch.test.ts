import { describe, expect, it, vi } from "vitest";
import type { PersonSearch, SearchState, Tag } from "./api";
import { notSearched } from "./api/search";
import * as ps from "./personsearch";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const person = (over: Partial<PersonSearch> = {}): PersonSearch => ({
  tag: 7,
  name: "Mira Hoshi",
  faces: "on",
  tagged: 31,
  byFace: 17,
  unsure: 12,
  looking: 0,
  ...over,
});
const searched = (people: PersonSearch[]): SearchState => ({ ...notSearched, active: true, people });

describe("a person searched (board 159)", () => {
  it("counts in the strip only the one person found by face, and says how many more are not sure", () => {
    expect(ps.stripPerson(searched([person()]))?.tag).toBe(7);
    expect(ps.stripPerson(searched([person(), person({ tag: 8 })]))).toBeUndefined();
    expect(ps.stripPerson(searched([person({ faces: "off" })]))).toBeUndefined();
    expect(ps.unsureText(searched([person()]))).toBe("12 more are not sure");
    expect(ps.unsureText(searched([person({ unsure: 0 })]))).toBeUndefined();
  });

  it("says what matched on a tile and in Details", () => {
    const box = { x: 0, y: 0, w: 0, h: 0 };
    expect(ps.captionText({ id: 1, tagged: true, face: false, score: 0, box })).toBe("Tagged");
    expect(ps.captionText({ id: 1, tagged: false, face: true, score: 0.84, box })).toBe("By face 84%");
    expect(ps.captionText({ id: 1, tagged: true, face: true, score: 0.93, box })).toBe("Tagged and by face");
    expect(ps.foundByText({ id: 1, tagged: true, face: true, score: 0.93, box })).toBe("Tag and face");
    expect(ps.scoreText({ id: 1, tagged: true, face: false, score: 0, box })).toBe("");
  });

  it("puts a face's box on the tile as the picture covers it", () => {
    const box = { x: 0.25, y: 0.25, w: 0.5, h: 0.5 };
    expect(ps.boxOnTile(box, 0, 4 / 3, 4 / 3)).toEqual(box);
    // a square picture on a 4:3 tile shows its middle three quarters of the height
    expect(ps.boxOnTile(box, 0, 1, 4 / 3)).toEqual({ x: 0.25, y: 0.25 / 0.75 - 0.125 / 0.75, w: 0.5, h: 0.5 / 0.75 });
    expect(ps.boxOnTile({ x: 0, y: 0, w: 0.1, h: 0.2 }, 1, 4 / 3, 4 / 3)).toEqual({ x: 0.8, y: 0, w: 0.2, h: 0.1 });
  });

  it("says why a person is found by the tag alone, or that faces are still looked for, never outside the library", () => {
    expect(ps.bannerOf(searched([person({ faces: "off" })]), true)?.action?.label).toBe("Open the tag");
    expect(ps.bannerOf(searched([person({ faces: "models" })]), true)?.text).toBe(
      "Mira Hoshi is found by the tag alone: the face models are not downloaded.",
    );
    expect(ps.bannerOf(searched([person({ looking: 1204 })]), true)?.text).toBe(
      "Faces are still looked for in 1,204 photos: more pictures of Mira Hoshi may be found.",
    );
    expect(ps.bannerOf(searched([person()]), true)).toBeUndefined();
    expect(ps.bannerOf(searched([person({ faces: "off" })]), false)).toBeUndefined();
  });

  it("says in the list how many are tagged and how many more by face", () => {
    const tag = { type: "person", count: 31, byFace: true, foundByFace: 17, builtin: "" } as const;
    const full: Tag = {
      ...tag,
      id: 7,
      name: "Mira Hoshi",
      series: [],
      characters: 0,
      otherNames: [],
      suggested: 0,
      aliases: [],
      description: "",
      media: "any",
      links: [],
    };
    expect(ps.personHint(full, "Person")).toBe("Person · 31 tagged · 17 by face");
    expect(ps.personHint({ ...full, byFace: false }, "Person")).toBe("Person · 31 tagged");
    expect(ps.personHint({ ...full, type: "general" }, "General")).toBeUndefined();
  });
});
