import { describe, expect, it, vi } from "vitest";
import { fileRead } from "./fileread";

/** A promise the test settles by hand. */
function deferred<T>() {
  let resolve: (value: T) => void = () => undefined;
  let reject: (err: unknown) => void = () => undefined;
  const promise = new Promise<T>((yes, no) => {
    resolve = yes;
    reject = no;
  });
  return { promise, resolve, reject };
}

describe("fileRead", () => {
  it("shows what was read of the file wanted, and nothing once forgotten", async () => {
    const reader = fileRead((file) => Promise.resolve(`detail ${file}`), vi.fn());
    await reader.read(7);
    expect(reader.shown.value).toEqual({ file: 7, data: "detail 7" });
    expect(reader.wanted()).toBe(7);
    reader.forget();
    expect(reader.shown.value).toBeNull();
    expect(reader.wanted()).toBeUndefined();
  });

  it("drops the answer for a file no longer wanted, even when it comes last", async () => {
    const first = deferred<string>();
    const reader = fileRead((file) => (file === 1 ? first.promise : Promise.resolve("two")), vi.fn());
    const one = reader.read(1);
    await reader.read(2);
    first.resolve("one");
    await one;
    expect(reader.shown.value).toEqual({ file: 2, data: "two" });
  });

  it("drops an answer that comes after the viewer let go", async () => {
    const answer = deferred<string>();
    const reader = fileRead(() => answer.promise, vi.fn());
    const reading = reader.read(3);
    reader.forget();
    answer.resolve("late");
    await reading;
    expect(reader.shown.value).toBeNull();
  });

  it("reads again keeping what is shown, and not at all when nothing is wanted", async () => {
    let n = 0;
    const fetch = vi.fn((file: number) => Promise.resolve(`${file}:${++n}`));
    const reader = fileRead(fetch, vi.fn());
    await reader.again();
    expect(fetch).not.toHaveBeenCalled();
    await reader.read(4);
    const again = reader.again();
    expect(reader.shown.value).toEqual({ file: 4, data: "4:1" });
    await again;
    expect(reader.shown.value).toEqual({ file: 4, data: "4:2" });
  });

  it("reports a failure only for the file still wanted", async () => {
    const failing = deferred<string>();
    const fail = vi.fn();
    const reader = fileRead((file) => (file === 5 ? failing.promise : Promise.reject(new Error("six"))), fail);
    const five = reader.read(5);
    reader.forget();
    failing.reject(new Error("five"));
    await five;
    expect(fail).not.toHaveBeenCalled();
    await reader.read(6);
    expect(fail).toHaveBeenCalledWith(new Error("six"), 6);
  });
});
