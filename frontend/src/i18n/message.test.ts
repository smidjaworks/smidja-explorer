import { describe, expect, it } from "vitest";
import { chooseText, interpolate, namesOf, pluralForm, render, type PluralForms } from "./message";

const files: PluralForms = { one: "{count} file", other: "{count} files" };

describe("plural forms", () => {
  it("follows the language's rules", () => {
    expect(pluralForm("en", 1)).toBe("one");
    expect(pluralForm("en", 0)).toBe("other");
    expect(pluralForm("pl", 3)).toBe("few");
    expect(pluralForm("pl", 5)).toBe("many");
  });

  it("chooses the sentence for the count", () => {
    expect(chooseText(files, { count: 1 }, "en")).toBe("{count} file");
    expect(chooseText(files, { count: 2 }, "en")).toBe("{count} files");
  });

  it("falls back to the other form when the language's form is not written", () => {
    expect(chooseText(files, { count: 3 }, "pl")).toBe("{count} files");
  });

  it("leaves a plain sentence alone", () => {
    expect(chooseText("Places", {}, "en")).toBe("Places");
  });
});

describe("interpolate", () => {
  it("puts values in place of their names", () => {
    expect(interpolate("{a} of {b}", { a: "one", b: "two" }, "en")).toBe("one of two");
  });

  it("formats numbers for the locale", () => {
    expect(interpolate("{count} files", { count: 150000 }, "en")).toBe("150,000 files");
    expect(interpolate("{count} Dateien", { count: 150000 }, "de")).toBe("150.000 Dateien");
  });

  it("keeps a name it has no value for", () => {
    expect(interpolate("Open {path}", {}, "en")).toBe("Open {path}");
  });

  it("does not read a value as a pattern", () => {
    expect(interpolate("Open {path}", { path: "C:\\$1\\{name}" }, "en")).toBe("Open C:\\$1\\{name}");
  });
});

describe("render", () => {
  it("chooses the form and fills it", () => {
    expect(render(files, { count: 1 }, "en")).toBe("1 file");
    expect(render(files, { count: 1200 }, "en")).toBe("1,200 files");
  });
});

describe("namesOf", () => {
  it("lists each name once, over every form", () => {
    expect(namesOf("{a} and {b} and {a}")).toEqual(["a", "b"]);
    expect(namesOf(files)).toEqual(["count"]);
    expect(namesOf("Places")).toEqual([]);
  });
});
