// failure(): an action's refusal goes when the next action starts, a read's
// failure once a read works; `then` follows only an action that worked.

import { signal } from "@preact/signals";
import { describe, expect, it, vi } from "vitest";
import { failure } from "./apiError";

/** What a rejected call to Go throws: its APIError as the cause. */
const refusal = (reason: string): Error =>
  new Error("refused", { cause: { code: "invalid", reason, message: reason } });

describe("failure", () => {
  it("keeps an action's refusal until the next action starts or it is dismissed", async () => {
    const f = failure();
    const then = vi.fn();
    expect(await f.run(() => Promise.reject(refusal("one")), then)).toBe(false);
    expect(f.error.value?.reason).toBe("one");
    expect(then).not.toHaveBeenCalled();

    let seen: string | undefined = "unset";
    expect(
      await f.run(async () => {
        seen = f.error.value?.reason;
      }, then),
    ).toBe(true);
    expect(seen).toBeUndefined();
    expect(then).toHaveBeenCalledOnce();

    await f.run(() => Promise.reject(refusal("two")));
    f.dismiss();
    expect(f.error.value).toBeNull();
  });

  it("reads into a signal, and keeps a read's failure until a read works", async () => {
    const f = failure();
    const into = signal<number | null>(null);
    expect(await f.read(into, () => Promise.reject(refusal("away")))).toBe(false);
    expect(f.error.value?.reason).toBe("away");
    expect(into.value).toBeNull();

    let seen: string | undefined;
    expect(
      await f.read(into, async () => {
        seen = f.error.value?.reason;
        return 7;
      }),
    ).toBe(true);
    expect(seen).toBe("away");
    expect(into.value).toBe(7);
    expect(f.error.value).toBeNull();
  });

  it("keeps a failure handed to it until it is dismissed", () => {
    const f = failure();
    f.fail(refusal("gone"));
    expect(f.error.value?.reason).toBe("gone");
    f.fail(new Error("plain"));
    expect(f.error.value).toEqual({ code: "internal", message: "plain" });
    f.dismiss();
    expect(f.error.value).toBeNull();
  });
});
