// What a line of the Queue and a pass that ended say (board 6).

import { describe, expect, it, vi } from "vitest";
import { activityOf, lineOf } from "../test/fakeApi";
import {
  barOf,
  cardDetail,
  cardName,
  countText,
  lastText,
  lineName,
  nowText,
  passText,
  stateText,
  stepText,
} from "./linesText";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const noon = new Date(2026, 10, 30, 12, 0).getTime();

describe("a line's words", () => {
  it("names each line as the board draws it", () => {
    expect(lineName(lineOf({ kind: "classify" }))).toBe("Tags from your examples");
    expect(lineName(lineOf({ kind: "merge" }))).toBe("Suggestions for review");
    expect(lineName(lineOf({ kind: "lookalike" }))).toBe("Look-alike groups");
  });

  it("says what a line waits for, why it is held, and when it passed", () => {
    expect(stateText(lineOf({ kind: "merge", state: "waiting", reason: "waits:describe" }))).toBe(
      "Waiting for image similarity",
    );
    expect(stateText(lineOf({ kind: "census", state: "waiting", reason: "more_tags" }))).toBe("Waiting for more tags");
    expect(stateText(lineOf({ kind: "check", reason: "passed" }))).toBe("Passed");
    expect(stateText(lineOf({ kind: "scan", state: "paused" }))).toBe("Paused until you resume");
  });

  it("counts x of y with a bar where it can, the files due for the merge, and when an idle line last finished", () => {
    const working = lineOf({ kind: "thumbnail", state: "working", done: 380, total: 412 });
    expect(countText(working, noon)).toBe("380 of 412");
    expect(barOf(working)).toEqual({ value: 380, max: 412 });
    const fetching = lineOf({ kind: "download", state: "working", done: 31 * 1024 * 1024, total: 78 * 1024 * 1024 });
    expect(countText(fetching, noon)).toBe("31 MB of 78 MB");
    expect(countText(lineOf({ kind: "merge", state: "waiting", pending: 7 }), noon)).toBe("7 files due");
    expect(countText(lineOf({ kind: "scan", state: "working", done: 40 }), noon)).toBe("40 files found");
    expect(countText(lineOf({ kind: "classify", state: "waiting", done: 16 }), noon)).toBe("16 files");
    const watching = lineOf({ kind: "scan", state: "waiting", reason: "watching", done: 6 }); // the walk's 4 and 2 the watch added
    expect(countText(watching, noon)).toBe("6 files found");
    const last = new Date(2026, 10, 30, 9, 5).getTime();
    expect(countText(lineOf({ kind: "search", lastMs: last }), noon)).toBe(lastText(last, noon));
    expect(lastText(last, noon)).toMatch(/^Last finished /);
    expect(barOf(lineOf({ kind: "search", total: 5, done: 5 }))).toBeNull();
  });

  it("says what a line is doing now", () => {
    expect(nowText(lineOf({ kind: "sources", now: { code: "readLater", path: "", count: 3, model: "" } }))).toBe(
      "3 in use by another program, read again later",
    );
    expect(nowText(lineOf({ kind: "scan" }))).toBeNull();
    const poses = "D:\\Refs\\Poses";
    expect(
      nowText(lineOf({ kind: "merge", now: { code: "fromModel", path: poses, count: 0, model: "pixai-tagger-v0.9" } })),
    ).toBe("From new tags of pixai-tagger-v0.9, in D:\\Refs\\Poses");
    expect(nowText(lineOf({ kind: "merge", now: { code: "folder", path: poses, count: 0, model: "" } }))).toBe(
      "Updating suggestions for review in D:\\Refs\\Poses",
    );
    expect(nowText(lineOf({ kind: "compare", now: { code: "compare", path: "", count: 0, model: "" } }))).toBe(
      "The active tagger reads the sample",
    );
  });
});

describe("a pass's words", () => {
  it("says what a pass did, with failures, or why it stopped", () => {
    expect(passText(activityOf({ kind: "merge", files: 12, made: 3 }))).toBe("12 files; 3 new suggestions");
    expect(passText(activityOf({ kind: "thumbnail", files: 40, failed: 2 }))).toBe("40 files; 2 failed");
    expect(passText(activityOf({ kind: "merge", files: 9 }))).toBe("9 files");
    expect(passText(activityOf({ kind: "classify", files: 16 }))).toBe("16 files scored");
    expect(passText(activityOf({ kind: "classify", made: 58 }))).toBe("58 tags fitted again");
    expect(passText(activityOf({ kind: "compare", result: "stopped" }))).toBe("Stopped");
    expect(passText(activityOf({ kind: "describe", result: "stopped", reason: "battery" }))).toBe(
      "Stopped: the computer is on battery",
    );
  });

  it("names the step of a failed file", () => {
    expect(stepText("thumbnail")).toBe("Thumbnail");
    expect(stepText("sources")).toBe("Download sources and sidecar files");
  });
});

describe("the face models' two lines (board 146, section 4)", () => {
  const finds = lineOf({ kind: "describe", model: "yunet", role: "detector:face" });
  const reads = lineOf({ kind: "describe", model: "sface", role: "recogniser:face" });

  it("names a card after the work, the model beside it, as every model's card", () => {
    expect(cardName(finds)).toBe("Finding faces");
    expect(cardName(reads)).toBe("Reading faces");
    expect(cardDetail(finds)).toBe("yunet");
    expect(lineName(reads)).toContain("Reading faces");
  });

  it("waits for a tag with Recognise by face on, and the reader for the faces to be found", () => {
    expect(stateText({ ...finds, reason: "face_tag" })).toBe("Waiting for a tag with Recognise by face on");
    expect(stateText({ ...reads, state: "waiting", reason: "faces" })).toBe("Waiting for faces to be found");
  });

  it("counts the photos looked at with a bar", () => {
    const working = { ...finds, state: "working" as const, done: 12400, total: 31880 };
    expect(countText(working, noon)).toBe("12,400 of 31,880");
    expect(barOf(working)).toEqual({ value: 12400, max: 31880 });
  });
});
