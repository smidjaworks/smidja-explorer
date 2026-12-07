// The drop of files from Explorer handed to Wails (ADR 0022). Wails' Go side
// reads the point of a drop into ints (fileDropPayload's X and Y), so a
// point between pixels, as on a scaled screen, fails to decode and the drop
// is lost without a word: here the runtime is a stand-in that decodes as Go
// does.

import { afterEach, describe, expect, it, vi } from "vitest";
import { dropFilesAt } from "./window";

/** Wails' handlePlatformFileDrop as far as Go reads it: x and y must decode into ints. */
function goDecoding(): ReturnType<typeof vi.fn> {
  return vi.fn((filenames: string[], x: number, y: number) => {
    if (!Number.isInteger(x) || !Number.isInteger(y)) throw new Error(`cannot unmarshal number ${x} into int`);
    return filenames;
  });
}

afterEach(() => {
  Reflect.deleteProperty(window, "_wails");
});

describe("dropFilesAt", () => {
  it("hands Wails a point in whole pixels, which Go reads into ints, on a screen scaled 125% too", () => {
    const drop = goDecoding();
    Reflect.set(window, "_wails", { handlePlatformFileDrop: drop });
    expect(() => dropFilesAt(["D:/Refs/knight.png"], 300 / 1.25 + 0.8, 81 / 1.25)).not.toThrow();
    expect(drop).toHaveBeenCalledWith(["D:/Refs/knight.png"], 241, 65);
  });

  it("does nothing without the Wails runtime", () => {
    expect(() => dropFilesAt(["a"], 1.5, 2.5)).not.toThrow();
  });
});
