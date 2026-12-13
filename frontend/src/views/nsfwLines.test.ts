// The NSFW line of the menus (board 232) says what it does: Mark as NSFW,
// or Unmark NSFW when everything it is on is marked.

import { describe, expect, it, vi } from "vitest";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const { dirsLook, filesLook } = await import("./nsfwLines");

const ART = { id: 5, name: "Art", path: "C:\\Art" };

describe("the NSFW line on files", () => {
  it("marks while a file is not marked", () => {
    expect(filesLook([{ nsfw: "" }, { nsfw: "own" }])).toEqual({ label: "Mark as NSFW" });
  });
  it("unmarks when every file is marked", () => {
    expect(filesLook([{ nsfw: "own" }, { nsfw: "own" }])).toEqual({ label: "Unmark NSFW" });
  });
  it("is greyed with its reason when only the folder marks them", () => {
    const look = filesLook([{ nsfw: "folder" }]);
    expect(look.label).toBe("Unmark NSFW");
    expect(look.disabled).toBe(true);
    expect(look.reason).toBeDefined();
  });
});

describe("the NSFW line on folders", () => {
  const dir = { id: 7, name: "Studies", parent: 5, nsfw: false, nsfwBy: null as typeof ART | null };
  it("marks with everything in it while a folder is not marked", () => {
    expect(dirsLook([dir]).label).toBe("Mark as NSFW, with everything in it");
  });
  it("unmarks when every folder is marked", () => {
    expect(dirsLook([{ ...dir, nsfw: true }]).label).toBe("Unmark NSFW");
  });
  it("is greyed inside a marked folder", () => {
    const look = dirsLook([{ ...dir, nsfwBy: ART }]);
    expect(look).toMatchObject({ label: "Unmark NSFW", disabled: true, reason: "Because of the folder Art" });
  });
});
