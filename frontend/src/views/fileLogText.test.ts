// The words of the File log tab (board 62): the codes Go sends turned into
// words, the file of a row, the results with their tones, the days, and
// the summary's counts by what was done.

import { describe, expect, it } from "vitest";
import { fileLogEntryOf } from "../test/fakeFileWork";
import { opCounts } from "./FileLogTop";
import { byText, daysText, fileText, opText, resultWords, toneOf, tookText, whatText } from "./fileLogText";

const NOW = new Date(2026, 11, 1, 15).getTime();

describe("codes to words", () => {
  it("names ops and callers, and says so when one is not known", () => {
    expect(opText("trash")).toBe("To the recycle bin");
    expect(opText("commit")).toBe("Written");
    expect(opText("teleport")).toBe("Something else");
    expect(byText("job.watch")).toBe("Folder scans");
    expect(byText("ui.save-list")).toBe("You: save the list");
    expect(byText("")).toBe("Not known");
  });

  it("says a counted reads line by the files read, else by those looked at", () => {
    const reads = fileLogEntryOf({
      kind: "read",
      op: "reads",
      result: "",
      counts: { open: 2410, stat: 3 },
      path: "D:\\Refs",
      bytes: 48 * 1024 * 1024,
      from: "",
      to: "",
    });
    expect(whatText(reads)).toBe("Read 2,410 files");
    expect(whatText({ ...reads, counts: { list: 12, stat: 3600 } })).toBe("Looked at 3,612 files");
    expect(fileText(reads)).toBe("In D:\\Refs, 48 MB");
    expect(resultWords(reads)).toEqual({ text: "Counted", tone: undefined });
    expect(tookText(reads)).toBe("");
  });
});

describe("the file of a row", () => {
  it("says a move or copy to its folder, a rename in place by the new name, a trash of several by how many more", () => {
    const move = fileLogEntryOf({ op: "move", from: "D:\\Refs\\a.webp", to: "D:\\Refs\\Plates\\a.webp" });
    expect(fileText(move)).toBe("D:\\Refs\\a.webp to D:\\Refs\\Plates");
    const rename = fileLogEntryOf({ op: "rename", from: "D:\\Refs\\coat ref.jpg", to: "D:\\Refs\\coat.jpg" });
    expect(fileText(rename)).toBe("D:\\Refs\\coat ref.jpg to coat.jpg");
    const trash = fileLogEntryOf({ op: "trash", from: "", to: "", paths: ["D:\\a", "D:\\b"] });
    expect(fileText(trash)).toBe("D:\\a and 1 more");
    expect(fileText({ ...trash, paths: ["D:\\a"] })).toBe("D:\\a");
    expect(fileText(fileLogEntryOf({ op: "mkdir", from: "", to: "", path: "D:\\Refs\\Helms" }))).toBe(
      "D:\\Refs\\Helms",
    );
  });
});

describe("results", () => {
  it("say how it ended in the tone of its bar", () => {
    const e = fileLogEntryOf({});
    expect(resultWords({ ...e, result: "refused", err: "audit_unwritten" }).text).toBe(
      "Refused: the file log could not be written",
    );
    expect(toneOf({ ...e, result: "refused" })).toEqual({ tone: "danger" });
    expect(toneOf({ ...e, result: "unfinished" })).toEqual({ tone: "warn" });
    expect(toneOf(e)).toEqual({});
    expect(resultWords({ ...e, result: "unfinished", running: false }).text).toBe(
      "Unfinished: the app stopped during it",
    );
    expect(tookText({ ...e, result: "unfinished" })).toBe("");
    expect(tookText({ ...e, tookMs: -1 })).toBe("");
  });
});

describe("the days", () => {
  it("name today, yesterday, the ranges and a chosen range", () => {
    const today = new Date(2026, 11, 1).getTime();
    expect(daysText({ first: today, last: today, preset: "day" }, NOW)).toBe("Today, December 1, 2026");
    const before = new Date(2026, 10, 30).getTime();
    expect(daysText({ first: before, last: before, preset: "day" }, NOW)).toBe("Yesterday, November 30, 2026");
    expect(daysText({ first: 0, last: 0, preset: "all" }, NOW)).toBe("All the log keeps");
    expect(daysText({ first: new Date(2026, 10, 24).getTime(), last: today, preset: "last7" }, NOW)).toBe(
      "The last 7 days",
    );
    expect(daysText({ first: new Date(2026, 10, 24).getTime(), last: today, preset: "chosen" }, NOW)).toMatch(
      /November 24.*December 1, 2026/,
    );
  });
});

describe("the summary by what was done", () => {
  it("counts written together and the reads together, in the menu's order, none at zero", () => {
    expect(opCounts({ copy: 1112, move: 140, create: 3, commit: 3, list: 4, open: 2, reveal: 1 })).toEqual([
      { key: "copy", label: "Copied", n: 1112 },
      { key: "move", label: "Moved", n: 140 },
      { key: "written", label: "Written", n: 6 },
      { key: "reveal", label: "Shown in Explorer", n: 1 },
      { key: "reads", label: "Reads", n: 6 },
    ]);
  });
});
