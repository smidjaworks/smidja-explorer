import { describe, expect, it } from "vitest";
import { naming, type Named } from "./naming";

const empty: Named = { name: "", refused: "" };

/** A question open with a name typed, and a call that answers when told. */
function asked() {
  const q = naming<Named>();
  q.ask(empty);
  q.typeName("Coats");
  let calls = 0;
  const { promise, resolve, reject } = Promise.withResolvers<number>();
  const call = (): Promise<number> => {
    calls++;
    return promise;
  };
  return { q, call, resolve, reject, calls: () => calls };
}

describe("a question for a name", () => {
  it("makes one thing when it is confirmed twice, and closes", async () => {
    const { q, call, resolve, calls } = asked();
    const first = q.answer(call);
    const second = q.answer(call);
    resolve(7);
    expect(await second).toBeUndefined();
    expect(await first).toBe(7);
    expect(calls()).toBe(1);
    expect(q.asking.value).toBeNull();
  });

  it("stays open with why a name was refused, until another is typed, and can be confirmed again", async () => {
    const { q, call, reject } = asked();
    const answer = q.answer(call);
    reject(new Error("taken"));
    expect(await answer).toBeUndefined();
    expect(q.asking.value).toMatchObject({ name: "Coats" });
    expect(q.asking.value?.refused).not.toBe("");
    q.typeName("Hats");
    expect(q.asking.value?.refused).toBe("");
    expect(await q.answer(() => Promise.resolve(8))).toBe(8);
  });

  it("is not opened again by a refusal after it was closed, nor is the next one touched", async () => {
    const { q, call, reject } = asked();
    const answer = q.answer(call);
    q.cancel();
    q.ask({ name: "Next", refused: "" });
    reject(new Error("taken"));
    await answer;
    expect(q.asking.value).toEqual({ name: "Next", refused: "" });
  });
});
