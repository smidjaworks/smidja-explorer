// The start-up restore's other copies (board 122): the copy that failed its
// check is never offered again.

import { describe, expect, it, vi } from "vitest";
import { isOutOfSight, isStartup, otherCopies } from "./startup";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const copy = (path: string, madeMs: number) => ({ path, kind: "scheduled", madeMs, bytes: 10 });

describe("startup", () => {
  it("reads the window's kind and whether it is out of sight from its address", () => {
    expect(isStartup("?startup&background")).toBe(true);
    expect(isOutOfSight("?startup&background")).toBe(true);
    expect(isOutOfSight("?background")).toBe(true);
    expect(isOutOfSight("")).toBe(false);
    expect(isStartup("?background")).toBe(false);
  });

  it("leaves the copies that failed their check out of the other copies", () => {
    const all = [copy("D:/data/a.bak", 3), copy("D:/data/b.bak", 2), copy("D:/data/c.bak", 1)];
    expect(otherCopies(all, new Set(["D:/data/a.bak"])).map((c) => c.path)).toEqual(["D:/data/b.bak", "D:/data/c.bak"]);
    expect(otherCopies(all, new Set(["D:/data/a.bak", "D:/data/b.bak"])).map((c) => c.path)).toEqual(["D:/data/c.bak"]);
  });
});
