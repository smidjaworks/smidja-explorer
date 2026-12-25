// What a toast says and offers, as data: the sentence of each kind of
// notice with its values, its buttons with what each does, and whether it
// says something failed. Nothing is written in a language here.

import { describe, expect, it } from "vitest";
import type { MetadataResult, Step } from "./api";
import { ranFixture } from "./test/fakeExtensionRuns";
import { BULK_STEP_FILES, failureSentence, isBulkStep, isFailure, offersOf, say, sentenceOf } from "./noticetext";

const step = (over: Partial<Step> = {}): Step => ({
  id: 1,
  action: "tags.add",
  args: { tag: "rim light" },
  files: 5,
  state: "done",
  undoable: true,
  reason: "",
  createdMs: 0,
  undoneMs: 0,
  hasResult: false,
  ...over,
});

const written = (over: Partial<MetadataResult> = {}): MetadataResult => ({
  written: 0,
  again: 0,
  skipped: 0,
  failed: 0,
  failures: [],
  step: 0,
  ...over,
});

/** The ids of the buttons a notice offers. */
const acts = (told: Parameters<typeof offersOf>[0]): string[] => offersOf(told).map((o) => o.act.id);

describe("what a toast says", () => {
  it("says of a conflict answered for its ticked files what they are now and how many stay (board 152)", () => {
    expect(sentenceOf({ kind: "confirmedTag", name: "photo", count: 3, left: 9 })).toEqual(
      say("toast.conflictLeft", {
        answered: { write: "sentence", said: say("toast.conflictPicked", { name: "photo", count: 3 }), inside: false },
        count: 9,
      }),
    );
    expect(sentenceOf({ kind: "rejectedTag", name: "photo or art", count: 2 })).toEqual(
      say("toast.rejectedTag", { name: "photo or art", count: 2 }),
    );
  });

  it("is a sentence of the catalogue with the count, for the toasts of a count alone", () => {
    expect(sentenceOf({ kind: "deleted", count: 3 })).toEqual({ key: "toast.deleted", values: { count: 3 } });
    expect(sentenceOf({ kind: "copied", count: 1 })).toEqual(say("toast.pathsCopied", { count: 1 }));
  });

  it("says Ctrl+Z after a step of many files, whose toast stays longer (board 172)", () => {
    const many = step({ files: BULK_STEP_FILES + 1 });
    expect(sentenceOf({ kind: "step", step: many })).toEqual({
      key: "toast.stepBulk",
      values: { step: { write: "sentence", said: { text: "step", step: many }, inside: false } },
    });
    expect(isBulkStep({ kind: "step", step: many })).toBe(true);
    expect(isBulkStep({ kind: "step", step: step({ files: BULK_STEP_FILES }) })).toBe(false);
  });

  it("leaves an undo step's text to the views, alone or set inside the sentence", () => {
    const s = step();
    expect(sentenceOf({ kind: "step", step: s })).toEqual({ text: "step", step: s });
    expect(sentenceOf({ kind: "undone", step: s })).toEqual({
      key: "toast.undone",
      values: { step: { write: "sentence", said: { text: "step", step: s }, inside: true } },
    });
    expect(sentenceOf({ kind: "partly", step: s, done: 2, left: [] })).toEqual({
      text: "partly",
      step: s,
      done: 2,
      left: [],
    });
    expect(sentenceOf({ kind: "refused", step: s, reason: "gone" })).toEqual({
      text: "refused",
      step: s,
      reason: "gone",
    });
  });

  it("says files added to a collection: to the favourites, all new, or some there already", () => {
    const added = { kind: "added", name: "Hands", favourites: false, added: 4, already: 0 } as const;
    expect(sentenceOf({ ...added, favourites: true })).toEqual(say("toast.favourited", { count: 4 }));
    expect(sentenceOf(added)).toEqual(say("toast.added", { count: 4, name: "Hands" }));
    expect(sentenceOf({ ...added, already: 2 })).toEqual({
      key: "toast.addedAlready",
      values: {
        added: { write: "sentence", said: say("toast.files", { count: 4 }), inside: false },
        name: "Hands",
        count: 2,
      },
    });
  });

  it("gives a date, a time and a share as values written later", () => {
    expect(sentenceOf({ kind: "restored", atMs: 86_400_000 })).toEqual({
      key: "toast.restored",
      values: { date: { write: "date", value: 86_400_000 } },
    });
    expect(sentenceOf({ kind: "runningNow", untilMs: 5000 })).toEqual({
      key: "toast.runningNow",
      values: { time: { write: "time", value: 5000 } },
    });
    expect(sentenceOf({ kind: "defaultsBack", what: "limits" })).toMatchObject({ key: "toast.defaultsBack.limits" });
    expect(offersOf({ kind: "defaultsBack", what: "tagDisplay" })).toEqual([
      { label: { key: "toast.putBack", values: {} }, act: { id: "putBackDefaults", what: "tagDisplay" } },
    ]);
    const said = sentenceOf({ kind: "lookalikes", tighter: true, tau: 0.88, groups: 3, files: 9 });
    expect(said).toMatchObject({
      key: "lookalikes.toast.tighter",
      values: { alike: { write: "percent", value: 0.88 } },
    });
    expect(sentenceOf({ kind: "lookalikes", tighter: false, tau: 0.8, groups: 3, files: 9 })).toMatchObject({
      key: "lookalikes.toast.looser",
    });
  });

  it("says metadata files written: with failures, none to write, or how many", () => {
    expect(sentenceOf({ kind: "metadataWritten", result: written({ written: 5, again: 2, failed: 1 }) })).toMatchObject(
      {
        key: "metafiles.toast.failed",
        values: { count: 1, written: { said: say("metafiles.toast.written", { count: 7 }) } },
      },
    );
    expect(sentenceOf({ kind: "metadataWritten", result: written({ skipped: 9 }) })).toEqual(
      say("metafiles.toast.none", { count: 9 }),
    );
    expect(sentenceOf({ kind: "metadataWritten", result: written({ written: 3 }) })).toEqual(
      say("metafiles.toast.written", { count: 3 }),
    );
  });

  it("names the key by a code where the notice carries one", () => {
    expect(sentenceOf({ kind: "suggested", end: "noModel", count: 2, checks: 0 })).toMatchObject({
      key: "toast.suggested.noModel",
    });
    expect(sentenceOf({ kind: "imageSearch", refusal: "tooMany" })).toEqual(say("outside.tooMany"));
    expect(sentenceOf({ kind: "checked", count: 8, failed: 0 })).toEqual(say("toast.checked", { count: 8 }));
    expect(sentenceOf({ kind: "checked", count: 8, failed: 2 })).toMatchObject({ key: "toast.checkedFailed" });
    expect(sentenceOf({ kind: "copiedUp", count: 4, dest: "Art", subfolders: 1 })).toMatchObject({
      key: "toast.copiedUpOne",
    });
    expect(sentenceOf({ kind: "copiedUp", count: 4, dest: "Art", subfolders: 3 })).toEqual(
      say("toast.copiedUp", { count: 4, dest: "Art", folders: 3 }),
    );
  });
});

describe("a picture from a web browser (board 136)", () => {
  it("says where it was saved, and offers Undo and Show that folder", () => {
    const saved = { kind: "webSaved", count: 1, dest: "refs", dir: 7 } as const;
    expect(sentenceOf(saved)).toEqual(say("toast.webSaved", { dest: "refs" }));
    expect(offersOf(saved).map((o) => o.act)).toEqual([{ id: "undo" }, { id: "openFolder", dir: 7 }]);
    expect(isFailure(saved)).toBe(false);
  });

  it("says why it was not saved, the host of a fetch that failed named, and fails", () => {
    const refused = (reason: string): Parameters<typeof offersOf>[0] => ({
      kind: "webRefused",
      reason,
      host: "cdn.example.org",
    });
    expect(sentenceOf(refused("web_fetch_failed"))).toEqual(
      say("toast.web.web_fetch_failed", { host: "cdn.example.org" }),
    );
    expect(sentenceOf(refused("web_too_large"))).toEqual(say("toast.web.web_too_large"));
    expect(sentenceOf(refused("something_new"))).toEqual(say("toast.web.web_not_saved"));
    expect(isFailure(refused("web_no_picture"))).toBe(true);
  });

  it("offers Privacy settings only when fetching is off", () => {
    expect(offersOf({ kind: "webRefused", reason: "web_fetch_off", host: "" })[0]?.act).toEqual({
      id: "openSettings",
      section: "privacy",
    });
    expect(acts({ kind: "webRefused", reason: "web_no_picture", host: "" })).toEqual([]);
  });
});

describe("what a toast offers", () => {
  it("is Undo for a step that can be undone, Redo for one undone, and nothing for a plain count", () => {
    expect(offersOf({ kind: "deleted", count: 3 })).toEqual([{ label: say("toast.undo"), act: { id: "undo" } }]);
    expect(acts({ kind: "undone", step: step() })).toEqual(["redo"]);
    expect(acts({ kind: "copied", count: 3 })).toEqual([]);
  });

  it("is Undo and Show, which opens the folder, after files were copied or moved", () => {
    expect(offersOf({ kind: "movedTo", count: 2, dest: "Art", dir: 5 })).toEqual([
      { label: say("toast.undo"), act: { id: "undo" } },
      { label: say("toast.show"), act: { id: "openFolder", dir: 5 } },
    ]);
    expect(acts({ kind: "imported", count: 2, dest: "Art" })).toEqual(["undo", "showImport"]);
  });

  it("follows what the writing of metadata files did", () => {
    const failed = written({ written: 5, failed: 1, step: 7 });
    expect(offersOf({ kind: "metadataWritten", result: failed })).toEqual([
      { label: say("toast.undo"), act: { id: "undo" } },
      { label: say("metafiles.toast.show", { count: 1 }), act: { id: "showMetaFailures", result: failed } },
    ]);
    expect(offersOf({ kind: "metadataWritten", result: written({ written: 5, step: 7 }) })).toEqual([
      { label: say("toast.undo"), act: { id: "undo" } },
      { label: say("metafiles.toast.fileLog"), act: { id: "openFileLog", step: 7 } },
    ]);
    expect(acts({ kind: "metadataWritten", result: written({ skipped: 5 }) })).toEqual([]);
  });

  it("leads to where the notice points", () => {
    expect(acts({ kind: "exported", files: 9, name: "a.jsonl" })).toEqual(["revealExport"]);
    expect(offersOf({ kind: "exportImported", files: 9, step: 4 })[0]?.act).toEqual({ id: "undoImport", step: 4 });
    expect(acts({ kind: "suggested", end: "noModel", count: 2, checks: 0 })).toEqual(["showSuggested", "openModels"]);
    expect(acts({ kind: "checked", count: 8, failed: 2 })).toEqual(["showSuggested", "showCheckFailures"]);
    expect(offersOf({ kind: "checked", count: 8, failed: 0 })[0]?.act).toEqual({ id: "showSuggested", checked: true });
    expect(offersOf({ kind: "deletingOff" })[0]?.act).toEqual({ id: "openSettings", section: "files" });
    expect(offersOf({ kind: "updateCheckFailed", version: "1.2" })[0]?.act).toEqual({
      id: "openSettings",
      section: "updates",
    });
    expect(acts({ kind: "updated", version: "1.2" })).toEqual(["whatsNew"]);
    expect(acts({ kind: "refused", step: step(), reason: "gone" })).toEqual(["openHistory"]);
    expect(acts({ kind: "runningNow", untilMs: 1 })).toEqual(["stopRunNow"]);
  });

  it("says what a look for sequences found, and offers Show them only when it suggested some", () => {
    expect(sentenceOf({ kind: "sequencesLooked", suggested: 0, maybe: 0 })).toMatchObject({
      key: "sequences.look.none",
    });
    expect(sentenceOf({ kind: "sequencesLooked", suggested: 3, maybe: 0 })).toMatchObject({
      key: "sequences.look.found",
      values: { count: 3 },
    });
    expect(sentenceOf({ kind: "sequencesLooked", suggested: 3, maybe: 1 })).toMatchObject({
      key: "sequences.look.foundMaybe",
      values: { count: 3, maybe: 1 },
    });
    expect(acts({ kind: "sequencesLooked", suggested: 3, maybe: 1 })).toEqual(["openSequences"]);
    expect(acts({ kind: "sequencesLooked", suggested: 0, maybe: 0 })).toEqual([]);
  });
});

describe("a toast that says something failed", () => {
  it("is an undo refused, a folder not moved, an update not installed, and work that left failures", () => {
    expect(isFailure({ kind: "refused", step: step(), reason: "gone" })).toBe(true);
    expect(isFailure({ kind: "dataNotMoved" })).toBe(true);
    expect(isFailure({ kind: "checked", count: 8, failed: 2 })).toBe(true);
    expect(isFailure({ kind: "checked", count: 8, failed: 0 })).toBe(false);
    expect(isFailure({ kind: "metadataWritten", result: written({ failed: 1 }) })).toBe(true);
    expect(isFailure({ kind: "deleted", count: 3 })).toBe(false);
  });
});

describe("a run's failure", () => {
  const ran = (failure: string, code: string): Parameters<typeof sentenceOf>[0] => ({
    kind: "extensionRan",
    extension: "Lookup",
    command: "Find",
    ran: {
      run: "r1",
      extension: "lookup",
      command: "find",
      state: "failed",
      done: 0,
      calls: 1,
      files: 1,
      failed: 0,
      failure,
      code,
      message: "",
      toast: "",
      openSearch: "",
      openFile: 0,
      hasView: false,
      dialog: "",
      written: { added: 0, removed: 0, files: 0, made: [], claims: 0, step: 0 },
      refused: [],
    },
  });
  const why = (said: ReturnType<typeof sentenceOf>): unknown => ("key" in said ? said.values["why"] : undefined);

  it("says the kind with the tool's code, and a kind the catalogue lacks as the other failure", () => {
    expect(why(sentenceOf(ran("error", "E42")))).toEqual({
      write: "sentence",
      said: say("ext.failure.withCode", {
        failure: { write: "sentence", said: say("ext.failure.error"), inside: false },
        code: "E42",
      }),
      inside: true,
    });
    expect(why(sentenceOf(ran("brand_new", "")))).toEqual({
      write: "sentence",
      said: say("ext.failure.other"),
      inside: true,
    });
  });
});

describe("a run that passed over files", () => {
  it("says after what it found how many files got no answer", () => {
    const written = { added: 0, removed: 0, files: 0, made: [], claims: 2, step: 0 };
    const told = (failed: number): ReturnType<typeof sentenceOf> =>
      sentenceOf({
        kind: "extensionRan",
        extension: "Lookup",
        command: "Find",
        ran: ranFixture({ calls: 3, files: 3, failed, written }),
      });
    const found = say("ext.ran.found", { extension: "Lookup", count: 2 });
    expect(told(0)).toEqual(found);
    expect(told(1)).toEqual(
      say("ext.ran.withRefused", {
        said: { write: "sentence", said: found, inside: false },
        refused: { write: "sentence", said: say("ext.ran.missed", { count: 1 }), inside: false },
      }),
    );
  });
});

describe("an extension's reply and failure", () => {
  const written = { added: 2, removed: 0, files: 2, made: [], claims: 0, step: 9 };

  it("says a failure in the tool's own message for an error, else in the app's words with the code", () => {
    expect(failureSentence("error", "E42", "The rule is broken")).toEqual(
      say("ext.failure.withCode", {
        failure: { write: "sentence", said: say("ext.failure.said", { message: "The rule is broken" }), inside: false },
        code: "E42",
      }),
    );
    expect(failureSentence("timed_out", "")).toEqual(say("ext.failure.timed_out"));
  });

  it("names a write that failed before what else was refused", () => {
    const refusal = (why: string, count: number): (typeof told)["reply"]["refused"][number] => ({
      why,
      count,
      permission: "",
      names: [],
    });
    const told: Extract<Parameters<typeof sentenceOf>[0], { kind: "placeReplied" }> = {
      kind: "placeReplied",
      reply: { toast: "", written, refused: [] },
      extension: "Rules",
      command: "Map",
    };
    const said = sentenceOf({
      ...told,
      reply: { ...told.reply, refused: [refusal("not_given", 1), refusal("failed", 3)] },
    });
    expect("key" in said ? said.values["refused"] : undefined).toEqual({
      write: "sentence",
      said: say("ext.ran.failedWrites", { count: 3 }),
      inside: false,
    });
  });

  it("toasts a place's reply as written, with Undo for its step", () => {
    const told = {
      kind: "placeReplied",
      reply: { toast: "", written, refused: [] },
      extension: "Rules",
      command: "Map",
    } as const;
    expect(sentenceOf(told)).toEqual(say("ext.ran.tagged", { extension: "Rules", count: 2 }));
    expect(offersOf(told).map((o) => o.act)).toEqual([{ id: "undo" }]);
  });
});
