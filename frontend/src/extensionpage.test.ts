// The calls of an extension's page: only the newest read of the page shown
// is taken, whichever answers last.

import { beforeEach, describe, expect, it, vi } from "vitest";
import type { ExtensionCall } from "./api";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const api = await import("./api");
const p = await import("./extensionpage");

/** A call whose answer is given later. */
function held<T>(): { promise: Promise<T>; answer: (v: T) => void } {
  let answer: (v: T) => void = () => undefined;
  const promise = new Promise<T>((resolve) => (answer = resolve));
  return { promise, answer };
}

beforeEach(() => p.leave());

describe("an extension's page", () => {
  it("drops an older read of its calls that answers after a newer one", async () => {
    vi.mocked(api.extensionCalls).mockResolvedValue([]);
    p.open("dead-links");
    const first = held<ExtensionCall[]>();
    const second = held<ExtensionCall[]>();
    vi.mocked(api.extensionCalls).mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);
    const a = p.readCalls();
    const b = p.readCalls();
    const newer: ExtensionCall[] = [];
    second.answer(newer);
    await b;
    const taken = p.calls.value;
    first.answer([]);
    await a;
    expect(p.calls.value).toBe(taken);
  });
});
