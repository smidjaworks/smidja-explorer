import { describe, expect, it } from "vitest";
import { asChoice, languageOf } from "./language";

describe("the language a choice shows", () => {
  it("follows Windows's display language when the build has it, else English", () => {
    expect(languageOf("system", "cs-CZ")).toBe("cs");
    expect(languageOf("system", "CS")).toBe("cs");
    expect(languageOf("system", "en-GB")).toBe("en");
    expect(languageOf("system", "de-DE")).toBe("en");
    expect(languageOf("system", "")).toBe("en");
  });

  it("is the chosen language whatever Windows shows", () => {
    expect(languageOf("en", "cs-CZ")).toBe("en");
    expect(languageOf("cs", "en-US")).toBe("cs");
  });

  it("reads a value it does not offer as Same as Windows", () => {
    expect(asChoice("cs")).toBe("cs");
    expect(asChoice("de")).toBe("system");
    expect(asChoice(undefined)).toBe("system");
  });
});
