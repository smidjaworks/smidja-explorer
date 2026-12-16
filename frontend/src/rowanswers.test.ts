// What Go says of the rows on screen about a search: each row asked about
// once for a text, and nothing of an earlier text touching a later one.

import { beforeEach, describe, expect, it, vi } from "vitest";
import * as problem from "./problem";
import { rowAnswers } from "./rowanswers";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

beforeEach(() => {
  problem.problem.value = null;
});

/** Lets the answers given so far be taken. */
const settled = (): Promise<void> => new Promise((done) => setTimeout(done, 0));

describe("rowAnswers", () => {
  it("asks about each row once, and says null of a row with nothing on it", async () => {
    const read = vi.fn(async () => new Map([[1, "one"]]));
    const rows = rowAnswers(read);
    rows.need("gold", [1, 2]);
    expect(rows.of("gold", 1)).toBeUndefined();
    await settled();
    rows.need("gold", [1, 2, 3]);
    expect(read.mock.calls).toEqual([
      [[1, 2], "gold"],
      [[3], "gold"],
    ]);
    expect(rows.of("gold", 1)).toBe("one");
    expect(rows.of("gold", 2)).toBeNull();
    expect(rows.of("red", 1)).toBeUndefined();
  });

  it("asks nothing and knows nothing without a search", async () => {
    const read = vi.fn(async () => new Map([[1, "one"]]));
    const rows = rowAnswers(read);
    rows.need("gold", [1]);
    await settled();
    rows.need("", [1]);
    expect(read).toHaveBeenCalledOnce();
    expect(rows.of("", 1)).toBeUndefined();
    expect(rows.of("gold", 1)).toBeUndefined();
  });

  it("asks again after a failure, which it shows", async () => {
    const read = vi.fn(async () => new Map([[1, "one"]]));
    read.mockRejectedValueOnce(new Error("disk gone"));
    const rows = rowAnswers(read);
    rows.need("gold", [1]);
    await settled();
    expect(problem.problem.value).not.toBeNull();
    rows.need("gold", [1]);
    await settled();
    expect(rows.of("gold", 1)).toBe("one");
  });

  it("lets a failure for an earlier text touch nothing of the new one, and shows no error", async () => {
    let refuse: (err: Error) => void = () => undefined;
    const read = vi.fn(async (_ids: number[], text: string): Promise<ReadonlyMap<number, string>> => {
      if (text === "gold") return new Promise((_, no) => (refuse = no));
      return new Map([[1, text]]);
    });
    const rows = rowAnswers(read);
    rows.need("gold", [1]);
    rows.need("red", [1]);
    refuse(new Error("disk gone"));
    await settled();
    rows.need("red", [1]);
    expect(read).toHaveBeenCalledTimes(2);
    expect(rows.of("red", 1)).toBe("red");
    expect(problem.problem.value).toBeNull();
  });
});
