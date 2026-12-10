import { describe, expect, it, vi } from "vitest";
import { wanted } from "./wanted";

const add =
  (n: number) =>
  (v: readonly number[]): readonly number[] => [...v, n];

describe("the latest list wanted", () => {
  it("sends the edits made at once as one, each from the last one wanted", async () => {
    const send = vi.fn(async (_id: string, _v: readonly number[]) => true);
    const l = wanted(send);
    void l.set("a", [1], add(2));
    expect(l.of("a")).toEqual([1, 2]);
    expect(await l.set("a", [1], add(3))).toBe(true);
    expect(send).toHaveBeenCalledTimes(1);
    expect(send).toHaveBeenCalledWith("a", [1, 2, 3]);
  });

  it("sends an edit made while one is on its way after it, from what was wanted", async () => {
    let answer: (ok: boolean) => void = () => undefined;
    const send = vi.fn((_id: string, _v: readonly number[]) => new Promise<boolean>((done) => (answer = done)));
    const l = wanted(send);
    const first = l.set("a", [], add(1));
    await vi.waitFor(() => expect(send).toHaveBeenCalledTimes(1));
    const second = l.set("a", [], add(2));
    answer(true);
    await vi.waitFor(() => expect(send).toHaveBeenCalledTimes(2));
    expect(send).toHaveBeenLastCalledWith("a", [1, 2]);
    answer(true);
    expect(await first).toBe(true);
    expect(await second).toBe(true);
  });

  it("keeps what was wanted until the list is read again, not while a send is on its way", async () => {
    const l = wanted<number>(async () => true);
    const sent = l.set("a", [], add(1));
    l.settle();
    expect(l.of("a")).toEqual([1]);
    await sent;
    expect(l.of("a")).toEqual([1]);
    expect(l.of("b")).toBeUndefined();
    l.settle();
    expect(l.of("a")).toBeUndefined();
  });

  it("lets a refused list go, and changes nothing for an edit that keeps the list", async () => {
    const send = vi.fn(async () => false);
    const l = wanted<number>(send);
    expect(await l.set("a", [], add(1))).toBe(false);
    expect(l.of("a")).toBeUndefined();
    expect(await l.set("a", [5], (v) => v)).toBe(true);
    expect(send).toHaveBeenCalledTimes(1);
  });

  it("keeps one slot per ID: a change of another made at once sends both", async () => {
    const send = vi.fn(async (_id: string, _v: readonly number[]) => true);
    const l = wanted(send);
    void l.set("a", [], add(1));
    expect(await l.set("b", [], add(2))).toBe(true);
    expect(send).toHaveBeenCalledWith("a", [1]);
    expect(send).toHaveBeenCalledWith("b", [2]);
    expect(l.of("a")).toEqual([1]);
    expect(l.of("b")).toEqual([2]);
  });
});
