import { describe, expect, it } from "vitest";
import { kindA, kindGroup, kindName, kindWord } from "./kindText";

describe("the kinds in words", () => {
  it("names each kind, in a sentence, with its article and over a group", () => {
    expect(kindName("person")).toBe("Person");
    expect(kindWord("artist")).toBe("artist");
    expect(kindA("artist")).toBe("an artist");
    expect(kindGroup("person")).toBe("People");
    expect(kindGroup("character")).toBe("Characters");
  });

  it("takes an unknown kind as general", () => {
    expect(kindName("wip")).toBe("General");
  });
});
