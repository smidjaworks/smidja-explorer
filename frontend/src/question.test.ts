import { describe, expect, it } from "vitest";
import { question } from "./question";

interface Ask {
  id: number;
  rows: readonly string[] | null;
  picked?: number;
}

describe("a question filled by a later answer", () => {
  it("takes what was read for it, beside what changed in it meanwhile", () => {
    const q = question<Ask>();
    const open = q.ask({ id: 1, rows: null });
    q.asking.value = { id: 1, rows: null, picked: 7 };
    open.fill({ rows: ["a"] });
    expect(q.take()).toEqual({ id: 1, rows: ["a"], picked: 7 });
    expect(q.asking.value).toBeNull();
  });

  it("leaves one opened since as it is, though it asks about the same", () => {
    const q = question<Ask>();
    const first = q.ask({ id: 1, rows: null });
    q.ask({ id: 1, rows: null });
    first.fill({ rows: ["old"] });
    expect(q.asking.value).toEqual({ id: 1, rows: null });
    expect(first.close()).toBe(false);
    expect(q.asking.value).not.toBeNull();
  });

  it("closes on its own failure, once, and never opens again", () => {
    const q = question<Ask>();
    const open = q.ask({ id: 1, rows: null });
    expect(open.close()).toBe(true);
    expect(open.close()).toBe(false);
    open.fill({ rows: ["late"] });
    expect(q.asking.value).toBeNull();
    const put = q.ask({ id: 2, rows: null });
    q.asking.value = null; // closed without cancel
    expect(put.close()).toBe(false);
  });
});
