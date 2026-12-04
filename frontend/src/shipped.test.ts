import { afterEach, describe, expect, it } from "vitest";
import { setLanguage } from "./i18n";
import { shownTagName } from "./shipped";

describe("the shipped medium names", () => {
  afterEach(() => setLanguage("en"));

  it("are shown in the app's language while the tag keeps its seeded name", () => {
    setLanguage("cs");
    expect(shownTagName({ name: "sketch", type: "medium" })).toBe("skica");
    expect(shownTagName({ name: "AI-generated", type: "medium" })).toBe("vytvořeno AI");
    setLanguage("en");
    expect(shownTagName({ name: "3D render", type: "medium" })).toBe("3D render");
  });

  it("leave a renamed medium and a tag of another kind as stored", () => {
    setLanguage("cs");
    expect(shownTagName({ name: "pencil sketch", type: "medium" })).toBe("pencil sketch");
    expect(shownTagName({ name: "Sketch", type: "medium" })).toBe("Sketch");
    expect(shownTagName({ name: "sketch", type: "general" })).toBe("sketch");
  });
});
