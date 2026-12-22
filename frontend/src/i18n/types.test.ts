// Tests of the catalogue's types. The lines under `@ts-expect-error` are the
// test: the type check fails if one of them starts to compile.

import { describe, expect, it } from "vitest";
import { defineLanguage, type Catalogue } from "./catalogue";
import { en } from "./en";
import { t } from "./index";

describe("t", () => {
  it("accepts a key with exactly the values its message takes", () => {
    expect(t("toolbar.back")).toBe("Back");
    expect(t("files.count", { count: 3 })).toBe("3 files");
  });

  it("rejects what the message does not allow", () => {
    const wrong = (): void => {
      // The key is given as the type too: left to infer it, the compiler works out the values of
      // every message of the catalogue at once, which takes minutes.
      // @ts-expect-error a key the catalogue does not have
      t<"toolbar.nowhere">("toolbar.nowhere");
      // @ts-expect-error a value is missing
      t("files.count");
      // @ts-expect-error a value the message does not take
      t("files.count", { count: 1, extra: 2 });
      // @ts-expect-error values for a message that takes none
      t("toolbar.back", { count: 1 });
      // @ts-expect-error count is a number
      t("files.count", { count: "3" });
    };
    expect(wrong).toBeTypeOf("function");
  });
});

describe("defineLanguage", () => {
  it("accepts a catalogue with every key", () => {
    const same: Catalogue = defineLanguage(en);
    expect(Object.keys(same)).toEqual(Object.keys(en));
  });

  it("rejects a catalogue that differs from the English one", () => {
    const wrong = (): void => {
      // @ts-expect-error a key English does not have
      defineLanguage({ ...en, "toolbar.extra": "Extra" });
      // @ts-expect-error a value name English does not take
      defineLanguage({ ...en, "toolbar.back": "Places in {city}" });
      // @ts-expect-error a value English names is left out
      defineLanguage({ ...en, "files.count": { one: "A file", other: "Files" } });
      // @ts-expect-error a plural where English has a sentence
      defineLanguage({ ...en, "toolbar.back": { one: "Place", other: "Places" } });
    };
    expect(wrong).toBeTypeOf("function");
  });
});
