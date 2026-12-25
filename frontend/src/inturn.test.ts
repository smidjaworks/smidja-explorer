// Saves one after another: the first at once, the next once the one before it
// has ended, a refused one holding up none after it.

import { describe, expect, it, vi } from "vitest";
import { inTurn } from "./inturn";
import { flush } from "./test/flush";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("saves in turn", () => {
  it("start at once when none is under way, and else wait for the one before", async () => {
    const save = inTurn();
    const begun: string[] = [];
    let release: () => void = () => undefined;
    const first = save(() => {
      begun.push("first");
      return new Promise<void>((done) => (release = done));
    });
    const second = save(async () => void begun.push("second"));
    await flush();
    expect(begun).toEqual(["first"]);
    release();
    expect(await Promise.all([first, second])).toEqual([true, true]);
    expect(begun).toEqual(["first", "second"]);
  });

  it("go on after one refused, which is the window's problem", async () => {
    const save = inTurn();
    const { problem } = await import("./problem");
    const refused = save(() => Promise.reject(new Error("refused")));
    const next = save(() => Promise.resolve());
    expect(await refused).toBe(false);
    expect(problem.value?.message).toBe("refused");
    expect(await next).toBe(true);
  });
});
