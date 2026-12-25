import { describe, expect, it } from "vitest";
import { formsIn, isMessageKey, textIn, translate } from "./catalogue";
import { en } from "./en";
import { errorText, namesAndMore, t } from "./index";
import { namesOf } from "./message";

describe("translate", () => {
  it("returns the text under a key", () => {
    expect(translate(en, "en", "toolbar.back")).toBe("Back");
  });

  it("fills values and chooses the plural form", () => {
    expect(translate(en, "en", "files.count", { count: 1 })).toBe("1 file");
    expect(translate(en, "en", "files.count", { count: 302 })).toBe("302 files");
  });
});

describe("textIn", () => {
  it("finds a key built from a code", () => {
    expect(textIn(en, "en", "queue.worker.state.ready")).toBe("Ready");
  });

  it("is undefined for a code the catalogue does not know", () => {
    expect(textIn(en, "en", "worker.state.dancing")).toBeUndefined();
    expect(textIn(en, "en", "toString")).toBeUndefined();
  });

  it("is undefined when a value the message needs is missing", () => {
    expect(textIn(en, "en", "files.count")).toBeUndefined();
    expect(textIn(en, "en", "files.count", { count: 2 })).toBe("2 files");
  });
});

describe("formsIn", () => {
  it("gives a sentence as the form other, and plural forms as they are", () => {
    expect(formsIn(en, "tray.line.idle")).toEqual({ other: "Up to date" });
    expect(formsIn(en, "tray.line.failed")).toEqual({ one: "{count} file failed", other: "{count} files failed" });
  });
});

describe("the active language", () => {
  it("t reads the English catalogue", () => {
    expect(t("sort.ascending", { name: "Name" })).toBe("Name ↑");
  });

  it("an error with a known code gets the catalogue's text", () => {
    expect(errorText({ code: "busy", message: "db locked" })).toBe(en["error.busy"]);
  });

  it("an error with an unknown code keeps its own message", () => {
    const message = "Something the catalogue has no words for";
    expect(errorText({ code: "brand_new", message })).toBe(message);
  });

  it("an error with a reason gets that reason's sentence with its values", () => {
    const err = { code: "not_found", reason: "folder_missing", message: "x", values: { path: "C:\\x" } };
    expect(errorText(err)).toBe("This folder does not exist: C:\\x");
  });

  it("writes the room needed and free as sizes", () => {
    const values = { path: "J:", need: "6120328397", free: "3435973837" };
    expect(errorText({ code: "file_system", reason: "models_move_no_room", message: "", values })).toBe(
      "J: has 3.2 GB free; the models need 5.7 GB. The app still uses the old folder.",
    );
  });

  it("a reason whose values are missing falls back to the code", () => {
    expect(errorText({ code: "not_found", reason: "folder_missing", message: "as sent" })).toBe(en["error.not_found"]);
  });

  it("an error with no reason gets its code's sentence, never Go's English", () => {
    for (const code of ["internal", "invalid", "unavailable", "not_found", "file_system", "denied", "busy"]) {
      expect(errorText({ code, message: "internal error; see the log" })).not.toBe("internal error; see the log");
    }
  });

  it("an unknown reason falls back to the code", () => {
    expect(errorText({ code: "busy", reason: "new_reason", message: "x" })).toBe(en["error.busy"]);
  });

  it("reads a count Go sent as text as a number, for the plural form", () => {
    const few = (count: string) =>
      errorText({ code: "invalid", reason: "compare_few", message: "x", values: { count, needed: "20" } });
    expect(few("1")).toBe("Confirm or reject tags on at least 20 files first; 1 file has answers.");
    expect(few("1500")).toBe("Confirm or reject tags on at least 20 files first; 1,500 files have answers.");
  });

  it("says one file and one entry in the singular", () => {
    const stated = (count: string) =>
      errorText({ code: "invalid", reason: "alias_kind_stated", message: "x", values: { alias: "def", count } });
    expect(stated("1")).toBe('The sources name "def" as another kind of tag, on 1 file');
    expect(stated("9")).toBe('The sources name "def" as another kind of tag, on 9 files');
    expect(translate(en, "en", "filelog.page.newest", { count: 1 })).toBe("The newest 1 entry that matches.");
    expect(translate(en, "en", "filelog.page.newest", { count: 200 })).toBe("The newest 200 entries that match.");
  });
});

describe("namesAndMore", () => {
  it("lists the names, and how many more there are", () => {
    expect(namesAndMore(["a.jpg", "b.jpg"], 2)).toBe("a.jpg, b.jpg");
    expect(namesAndMore(["a.jpg", "b.jpg"], 5)).toBe("a.jpg, b.jpg and 3 more");
    expect(namesAndMore([], 5)).toBe("");
  });
});

describe("the English catalogue", () => {
  it("has a key the guard recognises", () => {
    expect(isMessageKey("files.count")).toBe(true);
    expect(isMessageKey("nope")).toBe(false);
  });

  it("uses the same value names in every plural form of a message", () => {
    for (const message of Object.values(en)) {
      if (typeof message === "string") continue;
      const all = namesOf(message).sort();
      for (const form of Object.values(message)) expect(namesOf(form).sort()).toEqual(all);
    }
  });
});
