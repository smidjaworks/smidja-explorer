// The start-up restore's other copies (board 122): the copy that failed its
// check is never offered again.

import { describe, expect, it, vi } from "vitest";
import { otherCopies } from "./startup";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const copy = (path: string, madeMs: number) => ({ path, kind: "scheduled", madeMs, bytes: 10 });

describe("startup", () => {
  it("leaves the copies that failed their check out of the other copies", () => {
    const all = [copy("C:\d\a.bak", 3), copy("C:\d\b.bak", 2), copy("C:\d\c.bak", 1)];
    expect(otherCopies(all, new Set(["C:\d\a.bak"])).map((c) => c.path)).toEqual(["C:\d\b.bak", "C:\d\c.bak"]);
    expect(otherCopies(all, new Set(["C:\d\a.bak", "C:\d\b.bak"])).map((c) => c.path)).toEqual(["C:\d\c.bak"]);
  });
});
