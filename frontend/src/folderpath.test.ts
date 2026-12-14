import { afterEach, describe, expect, it } from "vitest";
import * as fp from "./folderpath";

describe("the parts of a path", () => {
  it("gives the last part, a separator at the end left out", () => {
    expect(fp.lastPart("C:\\Data\\library.db")).toBe("library.db");
    expect(fp.lastPart("C:\\Refs\\cosplay\\")).toBe("cosplay");
    expect(fp.lastPart("D:/scans/a.png")).toBe("a.png");
    expect(fp.lastPart("D:\\")).toBe("D:");
    expect(fp.lastPart("")).toBe("");
  });

  it("gives the folder a file is in", () => {
    expect(fp.folderPath("C:\\Refs\\a.png")).toBe("C:\\Refs");
    expect(fp.folderPath("D:\\a.png")).toBe("D:\\");
    expect(fp.folderPath("\\\\server\\share\\a.png")).toBe("\\\\server\\share");
    expect(fp.folderPath("a.png")).toBe("");
  });
});

describe("the Windows rules, the rule until Boot says another", () => {
  it("names a folder, a drive's top by its whole path", () => {
    expect(fp.baseName("C:\\Users\\me")).toBe("me");
    expect(fp.baseName("C:\\Users\\me\\")).toBe("me");
    expect(fp.baseName("C:\\")).toBe("C:\\");
    expect(fp.baseName("relative")).toBe("relative");
  });

  it("goes up, staying at a drive's top", () => {
    expect(fp.parentPath("C:\\Users\\me")).toBe("C:\\Users");
    expect(fp.parentPath("C:\\Users\\")).toBe("C:\\");
    expect(fp.parentPath("C:\\")).toBe("C:\\");
    expect(fp.parentPath("\\\\server\\share\\a")).toBe("\\\\server\\share");
  });

  it("joins with one separator", () => {
    expect(fp.joinPath("C:\\Models", "models", "clip")).toBe("C:\\Models\\models\\clip");
    expect(fp.joinPath("D:\\", "a.png")).toBe("D:\\a.png");
    expect(fp.joinPath("into", "name")).toBe("into\\name");
  });

  it("finds the drive, the volume and the top", () => {
    expect(fp.driveOf("e:\\x")).toBe("e:");
    expect(fp.driveOf("\\\\server\\share")).toBe("");
    expect(fp.volumeOf("d:\\Models")).toBe("D:");
    expect(fp.volumeOf("\\\\Server\\Share\\x")).toBe("\\\\server\\share");
    expect(fp.volumeOf("relative")).toBe("");
    expect(fp.isTop("D:")).toBe(true);
    expect(fp.isTop("D:\\")).toBe(true);
    expect(fp.isTop("D:\\a")).toBe(false);
  });

  it("compares without case, either slash, a separator at the end left out", () => {
    expect(fp.samePath("C:\\Refs\\", "c:/refs")).toBe(true);
    expect(fp.sameName("A.PNG", "a.png")).toBe(true);
    expect(fp.pathKey("D:\\Art\\")).toBe("d:\\art");
    expect(fp.within("C:\\Refs\\WIP", "c:\\refs")).toBe(true);
    expect(fp.within("C:\\Refs", "C:\\Refs\\")).toBe(true);
    expect(fp.within("C:\\Refsx", "C:\\Refs")).toBe(false);
    expect(fp.within("D:\\a", "D:\\")).toBe(true);
    expect(fp.below("C:\\Refs\\WIP\\2024", "c:\\refs")).toBe("WIP\\2024");
    expect(fp.below("D:\\WIP", "D:\\")).toBe("WIP");
    expect(fp.below("C:\\Refs", "C:\\Refs")).toBeUndefined();
    expect(fp.comparePaths("b", "A")).toBeGreaterThan(0);
  });
});

describe("a POSIX rule: a forward slash, case kept", () => {
  afterEach(() => fp.setPathRule("\\", true));

  it("takes a path apart and joins it", () => {
    fp.setPathRule("/", false);
    expect(fp.lastPart("/home/me/a.png")).toBe("a.png");
    expect(fp.lastPart("/home/me\\x")).toBe("me\\x");
    expect(fp.baseName("/")).toBe("/");
    expect(fp.folderPath("/a.png")).toBe("/");
    expect(fp.folderPath("/home/a.png")).toBe("/home");
    expect(fp.parentPath("/home")).toBe("/");
    expect(fp.parentPath("/")).toBe("/");
    expect(fp.joinPath("/", "home", "me")).toBe("/home/me");
  });

  it("has no drives and keeps case", () => {
    fp.setPathRule("/", false);
    expect(fp.driveOf("C:/x")).toBe("");
    expect(fp.volumeOf("/mnt/x")).toBe("");
    expect(fp.isTop("/")).toBe(true);
    expect(fp.samePath("/Home/", "/Home")).toBe(true);
    expect(fp.samePath("/Home", "/home")).toBe(false);
    expect(fp.sameName("A.png", "a.png")).toBe(false);
    expect(fp.within("/home/me", "/")).toBe(true);
    expect(fp.below("/home/me", "/home")).toBe("me");
  });

  it("falls back to Windows' rule when Boot says none", () => {
    fp.setPathRule(undefined, undefined);
    expect(fp.pathRule()).toEqual({ sep: "\\", foldCase: true });
  });
});
