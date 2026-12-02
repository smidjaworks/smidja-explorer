import { describe, expect, it, vi } from "vitest";
import { latest } from "./latest";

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

describe("latest", () => {
  it("takes the newest answer, even when an older one arrives after it", async () => {
    const reads = latest();
    const older = deferred<string>();
    const newer = deferred<string>();
    const taken: string[] = [];
    const first = reads.read(
      () => older.promise,
      (a) => taken.push(a),
    );
    const second = reads.read(
      () => newer.promise,
      (a) => taken.push(a),
    );
    newer.resolve("new");
    await second;
    older.resolve("old");
    await first;
    expect(taken).toEqual(["new"]);
  });

  it("reports the failure of the newest read only", async () => {
    const reads = latest();
    const older = deferred<string>();
    const fail = vi.fn();
    const first = reads.read(
      () => older.promise,
      () => undefined,
      fail,
    );
    await reads.read(
      () => Promise.reject(new Error("newer")),
      () => undefined,
      fail,
    );
    older.reject(new Error("older"));
    await first;
    expect(fail).toHaveBeenCalledTimes(1);
    expect(fail).toHaveBeenCalledWith(new Error("newer"));
  });
});

describe("latest, dropped", () => {
  it("takes no answer of a read under way", async () => {
    const reads = latest();
    const taken: string[] = [];
    let answer: (value: string) => void = () => undefined;
    const read = reads.read(
      () => new Promise<string>((yes) => (answer = yes)),
      (a) => taken.push(a),
    );
    reads.drop();
    answer("late");
    await read;
    expect(taken).toEqual([]);
  });
});

/** A read that can be stopped, as a call to Go is: stopping it rejects it. */
function stoppable() {
  const d = deferred<string>();
  const cancel = vi.fn(() => d.reject(new Error("cancelled")));
  return { promise: Object.assign(d.promise, { cancel }), cancel };
}

describe("latest, stopping", () => {
  it("stops the read a newer one replaces, and takes only the newer answer", async () => {
    const reads = latest();
    const older = stoppable();
    const fail = vi.fn();
    const taken: string[] = [];
    const first = reads.read(
      () => older.promise,
      (a) => taken.push(a),
      fail,
    );
    await reads.read(
      () => Promise.resolve("new"),
      (a) => taken.push(a),
      fail,
    );
    await first;
    expect(older.cancel).toHaveBeenCalledTimes(1);
    expect(taken).toEqual(["new"]);
    expect(fail).not.toHaveBeenCalled();
  });

  it("stops the read under way when the run is dropped", async () => {
    const reads = latest();
    const asked = stoppable();
    const read = reads.read(
      () => asked.promise,
      () => undefined,
    );
    reads.drop();
    await read;
    expect(asked.cancel).toHaveBeenCalledTimes(1);
  });
});
