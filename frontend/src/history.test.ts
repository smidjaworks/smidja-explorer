import { describe, expect, it } from "vitest";
import { amend, canGoBack, canGoForward, current, empty, LIMIT, peek, step, visit, type History } from "./history";

function visited(...entries: string[]): History<string> {
  return entries.reduce(visit, empty<string>());
}

describe("history", () => {
  it("starts empty, with nowhere to go", () => {
    const h = empty<string>();
    expect(current(h)).toBeUndefined();
    expect(canGoBack(h)).toBe(false);
    expect(canGoForward(h)).toBe(false);
  });

  it("has no way back from the first folder", () => {
    const h = visited("a");
    expect(current(h)).toBe("a");
    expect(canGoBack(h)).toBe(false);
  });

  it("goes back and forward through what was visited", () => {
    const h = visited("a", "b", "c");
    const back = step(h, -1);
    expect(current(back)).toBe("b");
    expect([canGoBack(back), canGoForward(back)]).toEqual([true, true]);
    expect(current(step(back, 1))).toBe("c");
    expect(current(step(step(back, -1), -1))).toBe("a");
  });

  it("stays where it is when there is no entry that way", () => {
    const h = visited("a", "b");
    expect(step(h, 1)).toBe(h);
    expect(step(step(h, -1), -1)).toEqual(step(h, -1));
  });

  it("looks at the next entry without going there", () => {
    const h = visited("a", "b");
    expect(peek(h, -1)).toBe("a");
    expect(peek(h, 1)).toBeUndefined();
    expect(current(h)).toBe("b");
  });

  it("forgets what was ahead when somewhere new is visited", () => {
    const h = visit(step(visited("a", "b", "c"), -2), "d");
    expect(h.entries).toEqual(["a", "d"]);
    expect(canGoForward(h)).toBe(false);
    expect(current(h)).toBe("d");
  });

  it("changes only the current entry with amend", () => {
    const h = amend(step(visited("a", "b", "c"), -1), (entry) => entry + "!");
    expect(h.entries).toEqual(["a", "b!", "c"]);
    expect(h.at).toBe(1);
  });

  it("has nothing to amend while empty", () => {
    const h = empty<string>();
    expect(amend(h, (entry) => entry + "!")).toBe(h);
  });

  it("drops the oldest entries past the limit", () => {
    let h = empty<number>();
    for (let i = 0; i < LIMIT + 5; i++) h = visit(h, i);
    expect(h.entries).toHaveLength(LIMIT);
    expect(h.entries[0]).toBe(5);
    expect(current(h)).toBe(LIMIT + 4);
  });

  it("never changes the history it was given", () => {
    const h = visited("a", "b");
    visit(h, "c");
    step(h, -1);
    amend(h, () => "x");
    expect(h).toEqual({ entries: ["a", "b"], at: 1 });
  });
});
