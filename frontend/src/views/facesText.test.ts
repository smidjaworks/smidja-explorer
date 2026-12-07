// What the viewer writes about a face (board 147): its row, its box's
// name, and the lines of its menu.

import { describe, expect, it, vi } from "vitest";
import type { FileFace, TagOnFile } from "../api";
import { freshApi } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const face = (over: Partial<FileFace> = {}): FileFace => ({
  number: 1,
  box: { x: 0.25, y: 0.25, w: 0.5, h: 0.5 },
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

/** Mira and Jun, persons recognised by face, in the vocabulary. */
async function people() {
  const { api } = await freshApi();
  const mira = await api.createTag("person", "Mira Hoshi");
  const jun = await api.createTag("person", "Jun Park");
  await api.setTagByFace(mira.id, true);
  await api.setTagByFace(jun.id, true);
  await (await import("../tagging")).readVocabulary();
  return { text: await import("./facesText"), faces: await import("../faces"), mira: mira.id, jun: jun.id };
}

const labels = (items: readonly unknown[]): string[] =>
  items.map((i) => (typeof i === "object" && i !== null && "label" in i ? String(i.label) : "-"));

describe("a face's row", () => {
  it("places the cut-out on the file's large thumbnail, by the size the faces were found in", async () => {
    const { text } = await people();
    const row = text.rowOf(face(), { id: 260, thumbV: "v1" }, { width: 800, height: 400 });
    expect(row.picture?.src).toContain("/thumb/260");
    expect(row.picture?.place).toBeDefined();
    expect(row.name).toBe("No one you named");
    expect(row.action).toBe("This is…");
    expect(text.rowOf(face(), undefined, { width: 800, height: 400 }).picture).toEqual({});
  });

  it("says what the owner said the face is not, and that a face is not read yet", async () => {
    const { text, jun } = await people();
    const no = { tag: jun, answer: "no" as const, box: face().box };
    expect(text.rowOf(face({ answers: [no] }), undefined, { width: 1, height: 1 }).detail).toBe(
      "You said: not Jun Park",
    );
    expect(text.rowOf(face({ read: false }), undefined, { width: 1, height: 1 }).detail).toBe("Not read yet");
    const failed = text.rowOf({ ...face(), failed: true }, undefined, { width: 1, height: 1 });
    expect(failed.detail).toBe("Could not be read");
    expect(failed.action).toBeUndefined();
  });
});

describe("a face taken for the picture's tag", () => {
  it("is the person in its row and on its box, with a note that it is not an answer, and Confirm", async () => {
    const { text, faces, mira } = await people();
    const taken = face({ taken: mira, suggested: mira, suggestedScore: 0.9 });
    const row = text.rowOf(taken, undefined, { width: 1, height: 1 });
    expect(row.name).toBe("Mira Hoshi");
    expect(row.detail).toBe("By the picture's tag");
    expect(row.action).toBe("Confirm");
    const who = faces.whoIs(taken);
    expect(text.boxLabel(who)).toBe("Mira Hoshi");
    expect(text.boxName(who)).toBe("Mira Hoshi, by the picture's tag");
    expect(text.lookOf(who)).toBe("yours");
  });

  it("offers Yes and Not for the person, once, then This is…, the other people of the picture, and find", async () => {
    const { text, mira, jun } = await people();
    const onFile: TagOnFile[] = [
      { tag: mira, name: "Mira Hoshi", type: "person", state: "confirmed", score: 1, producers: [] },
      { tag: jun, name: "Jun Park", type: "person", state: "confirmed", score: 1, producers: [] },
    ];
    const items = text.menuItems(face({ taken: mira }), onFile);
    expect(labels(items)).toEqual([
      "Yes, Mira Hoshi",
      "Not Mira Hoshi",
      "This is…",
      "This is Jun Park",
      "-",
      "Find pictures with this face",
      "All faces",
      "-",
      "Not a face",
    ]);
    expect(items[0]).toMatchObject({ value: `yes:${mira}` });
    expect(items[1]).toMatchObject({ value: `no:${mira}` });
  });
});

describe("a face's menu", () => {
  it("offers Yes and Not for a suggestion, then This is…, and find", async () => {
    const { text, jun } = await people();
    const items = text.menuItems(face({ suggested: jun, suggestedScore: 0.8 }), []);
    expect(labels(items)).toEqual([
      "Yes, Jun Park",
      "Not Jun Park",
      "This is…",
      "-",
      "Find pictures with this face",
      "All faces",
      "-",
      "Not a face",
    ]);
    expect(text.commandOf(`no:${jun}`)).toEqual({ act: "no", tag: jun });
  });

  it("offers the people confirmed on the picture for a face no one is named for", async () => {
    const { text, mira } = await people();
    const onFile: TagOnFile[] = [
      { tag: mira, name: "Mira Hoshi", type: "person", state: "confirmed", score: 1, producers: [] },
      { tag: 99, name: "portrait", type: "general", state: "confirmed", score: 1, producers: [] },
    ];
    expect(labels(text.menuItems(face(), onFile))).toEqual([
      "This is…",
      "This is Mira Hoshi",
      "-",
      "Find pictures with this face",
      "All faces",
      "-",
      "Not a face",
    ]);
  });

  it("offers Not and Clear for a face the owner named, and takes back a Not", async () => {
    const { text, mira, jun } = await people();
    const yes = { tag: mira, answer: "yes" as const, box: face().box };
    const no = { tag: jun, answer: "no" as const, box: face().box };
    expect(labels(text.menuItems(face({ answers: [yes, no] }), []))).toEqual([
      "This is…",
      "Not Mira Hoshi",
      "Clear the answer",
      "Take back “Not Jun Park”",
      "-",
      "Find pictures with this face",
      "All faces",
      "-",
      "Not a face",
    ]);
    expect(text.commandOf("find")).toEqual({ act: "find", tag: 0 });
    expect(text.commandOf("all")).toEqual({ act: "all", tag: 0 });
  });

  it("cannot look for a face the model has not read", async () => {
    const { text } = await people();
    const find = text.menuItems(face({ read: false }), []).at(-4);
    expect(find).toEqual(expect.objectContaining({ value: "find", disabled: true }));
  });
});
