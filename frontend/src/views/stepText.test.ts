import { describe, expect, it } from "vitest";
import type { Step, UndoHistory } from "../api";
import { inside } from "../i18n";
import { cut, partlyText, redoEntry, refusedText, stateText, stepText, undoEntry, whenText } from "./stepText";

const step = (over: Partial<Step>): Step => ({
  id: 1,
  action: "tags.add",
  args: { tag: "rim light" },
  files: 500,
  state: "done",
  undoable: true,
  reason: "",
  createdMs: 0,
  undoneMs: 0,
  hasResult: false,
  ...over,
});

const none = step({ id: 0, action: "" });
const history = (undo: Step, redo: Step = none): UndoHistory => ({ rev: 1, steps: [], undo, redo });

describe("the words of a step (board 42)", () => {
  it("names the extension a step was made for", () => {
    const args = { tag: "cat", by: "extension", extension: "dead-links", call: "c1" };
    expect(stepText(step({ args, files: 3 }))).toBe('dead-links: Added "cat" to 3 files');
  });
  it("says Recognise by face turned on in its own words, and off as before (board 214)", () => {
    const on = step({ action: "tag.by_face", args: { tag: "Kei Arima", state: "on" }, files: 0 });
    expect(stepText(on)).toBe("Recognise by face is on for Kei Arima. Suggestions come as their faces are matched.");
    const off = step({ action: "tag.by_face", args: { tag: "Kei Arima", state: "off" }, files: 0 });
    expect(stepText(off)).toBe('Changed whether "Kei Arima" is recognised by face');
  });
  it("says that the tag a merge left is never sent now either", () => {
    const args = { tag: "secret", into: "work", tags: "3", state: "neverSent" };
    const said = (action: string, files: number) => stepText(step({ action, args, files }));
    expect(said("tag.merge", 1)).toBe('Merged "secret" into "work": 1 file. "work" is never sent now either.');
    expect(said("tag.mergeMany", 41)).toBe('Merged 3 tags into "work": 41 files. "work" is never sent now either.');
    expect(said("tag.kindMerge", 0)).toBe(
      'Changed the kind of "secret" and merged it into "work", which is never sent now either',
    );
  });
  it("says that the tag a split made is never sent now either", () => {
    const args = { tag: "secret", alias: "mystery", name: "Mystery", state: "neverSent" };
    expect(stepText(step({ action: "tag.split", args, files: 0 }))).toBe(
      'Made "Mystery" a tag of its own, apart from "secret". "Mystery" is never sent now either.',
    );
  });
  it("names what each step did with the names Go kept", () => {
    expect(stepText(step({}))).toBe('Added "rim light" to 500 files');
    expect(stepText(step({ action: "review.confirm", args: { tag: "portrait" }, files: 1204 }))).toBe(
      'Confirmed "portrait" on 1,204 files',
    );
    expect(stepText(step({ action: "tag.merge", args: { tag: "rim lite", into: "rim light" }, files: 41 }))).toBe(
      'Merged "rim lite" into "rim light": 41 files',
    );
    expect(stepText(step({ action: "collection.add", args: { name: "Coat project", builtin: "" }, files: 38 }))).toBe(
      "Added 38 files to Coat project",
    );
    expect(
      stepText(step({ action: "collection.add", args: { name: "Favourites", builtin: "favourites" }, files: 1 })),
    ).toBe("Added 1 file to favourites");
    expect(stepText(step({ action: "view.save", args: { name: "Backlit armour" }, files: 0 }))).toBe(
      'Saved the view "Backlit armour"',
    );
    expect(
      stepText(step({ action: "file.move", args: { dest: "Refs\\Clothing\\Coats", count: "140" }, files: 140 })),
    ).toBe("Moved 140 files to Refs\\Clothing\\Coats");
    expect(stepText(step({ action: "missing.remove", args: {}, files: 12 }))).toBe(
      "Removed 12 missing files from the library",
    );
  });

  it("names both tags of two added at once, and counts three or more (board 64)", () => {
    const two = { tag: "aemeath", second: "wuthering waves", tags: "2" };
    expect(stepText(step({ action: "tags.addMany", args: two, files: 214 }))).toBe(
      'Added "aemeath" and "wuthering waves" to 214 files',
    );
    expect(stepText(step({ action: "tags.addMany", args: { ...two, tags: "4" }, files: 214 }))).toBe(
      "Added 4 tags to 214 files",
    );
  });

  it("falls back to a plain sentence for an action this UI does not know", () => {
    expect(stepText(step({ action: "future.thing", files: 3 }))).toBe("A change to 3 files");
  });

  it("names the step in the menu, cut at 48 characters, greyed words when there is none", () => {
    expect(undoEntry(history(step({})))).toBe('Undo: added "rim light" to 500 files');
    expect(redoEntry(history(none, step({ action: "file.delete", args: {}, files: 3 })))).toBe(
      "Redo: moved 3 files to the recycle bin",
    );
    expect(undoEntry(history(none))).toBe("Nothing to undo");
    expect(redoEntry(null)).toBe("Nothing to redo");
    const long = undoEntry(history(step({ args: { tag: "a very long tag name that goes on and on" } })));
    expect(long.length).toBeLessThanOrEqual("Undo: ".length + 48);
    expect(long.endsWith("…")).toBe(true);
    expect(cut("short", 48)).toBe("short");
  });

  it("keeps a name in capitals when it sets a step inside a sentence", () => {
    expect(inside("Added 3 files")).toBe("added 3 files");
    expect(inside("PNG files kept")).toBe("PNG files kept");
  });

  it("says the state: done, undone, can't be undone, couldn't be undone", () => {
    expect(stateText(step({}))).toBe("Done");
    expect(stateText(step({ state: "undone" }))).toBe("Undone");
    expect(stateText(step({ undoable: false, reason: "removed" }))).toBe("Can't be undone: removed for good");
    expect(stateText(step({ state: "blocked", reason: "changed" }))).toBe("Couldn't be undone: changed since");
    expect(stateText(step({ hasResult: true }))).toBe("Done · result kept");
    expect(stateText(step({ state: "undone", hasResult: true }))).toBe("Undone · result kept");
  });

  it("says why an undo changed nothing, by the rows the step changed", () => {
    expect(refusedText(step({}), "changed")).toBe("Couldn't undo: the tags changed since");
    expect(refusedText(step({ action: "collection.add" }), "changed")).toBe(
      "Couldn't undo: the collections changed since",
    );
    expect(refusedText(step({}), "not_in_order")).toBe("Undo the newer steps first");
  });

  it("says how a file step went in part", () => {
    const changed = Array.from({ length: 20 }, (_, i) => ({ path: `C:\\${i}.jpg`, reason: "file_changed" }));
    expect(partlyText(step({ action: "file.move" }), 480, changed)).toBe(
      "Moved 480 of 500 files back. 20 had changed since.",
    );
    expect(partlyText(step({ action: "file.rename" }), 11, [{ path: "C:\\a.jpg", reason: "name_taken" }])).toBe(
      "Renamed back 11 of 12 files. 1 name is taken.",
    );
  });
});

describe("when a step was made (board 42)", () => {
  const now = new Date(2026, 10, 30, 15, 0).getTime();

  it("says the time today, Yesterday the day before, and the day before that", () => {
    expect(whenText(new Date(2026, 10, 30, 14, 31).getTime(), now)).toMatch(/14:31|2:31/);
    expect(whenText(new Date(2026, 10, 29, 23, 59).getTime(), now)).toBe("Yesterday");
    expect(whenText(new Date(2026, 10, 26, 9, 0).getTime(), now)).toMatch(/26/);
  });
});
