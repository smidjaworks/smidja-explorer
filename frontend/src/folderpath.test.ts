import { describe, expect, it } from "vitest";
import { folderPath, lastPart } from "./folderpath";

describe("the parts of a path", () => {
  it("gives the last part, a separator at the end left out", () => {
    expect(lastPart("C:\\Data\\library.db")).toBe("library.db");
    expect(lastPart("C:\\Refs\\cosplay\\")).toBe("cosplay");
    expect(lastPart("D:/scans/a.png")).toBe("a.png");
    expect(lastPart("")).toBe("");
  });

  it("gives the folder a file is in", () => {
    expect(folderPath("C:\\Refs\\a.png")).toBe("C:\\Refs");
    expect(folderPath("D:\\a.png")).toBe("D:\\");
    expect(folderPath("a.png")).toBe("");
  });
});
