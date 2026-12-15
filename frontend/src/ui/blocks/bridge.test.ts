import { describe, expect, it, vi } from "vitest";
import {
  bridge,
  heightWithin,
  MAX_A_SECOND,
  MAX_ARGS,
  MAX_IN_FLIGHT,
  MAX_PAYLOAD,
  MAX_TOASTS_A_MINUTE,
  OPS,
  read,
  TOAST_GAP_MS,
  weighed,
  type BridgeWays,
  type ToComponent,
} from "./bridge";
import type { CanvasAnswer } from "./host";
import { flush } from "../../test/flush";

describe("a message read", () => {
  it("takes each of the six messages of the design in its shape", () => {
    expect(read({ type: "call", id: 1, op: "file.thumbnail", args: { ref: 7, size: 512 } })).toEqual({
      ok: true,
      message: { type: "call", id: 1, op: "file.thumbnail", args: { ref: 7, size: 512 } },
    });
    expect(read({ type: "call", id: "a", op: "tags.list" })).toEqual({
      ok: true,
      message: { type: "call", id: "a", op: "tags.list", args: {} },
    });
    expect(read({ type: "tool", id: 2, name: "match-preview", payload: [1, "x"] })).toEqual({
      ok: true,
      message: { type: "tool", id: 2, name: "match-preview", payload: [1, "x"] },
    });
    expect(read({ type: "tool", id: 2, name: "tick" })).toEqual({
      ok: true,
      message: { type: "tool", id: 2, name: "tick", payload: null },
    });
    expect(read({ type: "action", id: "use", values: { item: "m1" } })).toEqual({
      ok: true,
      message: { type: "action", id: "use", values: { item: "m1" } },
    });
    expect(read({ type: "action", id: "next" })).toEqual({
      ok: true,
      message: { type: "action", id: "next", values: {} },
    });
    expect(read({ type: "open", ref: 12 })).toEqual({ ok: true, message: { type: "open", ref: 12 } });
    expect(read({ type: "resize", height: 480.4 })).toEqual({ ok: true, message: { type: "resize", height: 480 } });
    expect(read({ type: "toast", text: "  Session done  " })).toEqual({
      ok: true,
      message: { type: "toast", text: "Session done" },
    });
    expect(read({ type: "escape" })).toEqual({ ok: true, message: { type: "escape" } });
  });

  it("knows every operation of the profile and no other", () => {
    for (const op of OPS) expect(read({ type: "call", id: 1, op }).ok).toBe(true);
    for (const op of ["file.bytes", "files.list", "library.restore", "tags.merge", "", 3, null, undefined]) {
      expect(read({ type: "call", id: 1, op })).toEqual({ ok: false, id: 1, error: "invalid" });
    }
  });

  it("drops what is no plain object of a known type", () => {
    const junk: unknown[] = [
      null,
      undefined,
      "call",
      7,
      [],
      [{ type: "open", ref: 1 }],
      {},
      { type: "reply", id: 1, value: 1 },
      { type: "data", data: {} },
      { type: "theme", mode: "dark" },
      { type: "navigate", url: "https://example.org" },
      { type: "constructor" },
      { type: "toString" },
      { type: 1 },
      new Map([["type", "open"]]),
      Object.create({ type: "open", ref: 1 }),
    ];
    for (const data of junk) expect(read(data)).toEqual({ ok: false });
  });

  it("answers an ask that does not fit with invalid when it names itself, and drops it when it does not", () => {
    const invalid: unknown[] = [
      { type: "call", id: 1, op: "search", args: [] },
      { type: "call", id: 1, op: "search", args: "x" },
      { type: "call", id: 1, op: "search", args: {}, more: 1 },
      { type: "call", id: 1, op: "search", args: {}, shown: "another-place" },
      { type: "call", id: 1 },
      { type: "tool", id: 1 },
      { type: "tool", id: 1, name: "" },
      { type: "tool", id: 1, name: 5 },
      { type: "tool", id: 1, name: "x".repeat(61) },
      { type: "tool", id: 1, name: "x", component: "other" },
      { type: "tool", id: 1, name: "x", payload: 10n },
      { type: "action", id: "use", values: [] },
      { type: "action", id: "use", values: {}, dialog: "d" },
      { type: "action", id: 4 }, // no action's id, but an ask's: answered
    ];
    for (const data of invalid) expect(read(data)).toMatchObject({ ok: false, error: "invalid" });
    const dropped: unknown[] = [
      { type: "call", op: "search" },
      { type: "call", id: 1.5, op: "search" },
      { type: "call", id: "", op: "search" },
      { type: "call", id: "x".repeat(65), op: "search" },
      { type: "call", id: {}, op: "search" },
      { type: "tool", id: null, name: "x" },
      { type: "action", id: {} },
    ];
    for (const data of dropped) expect(read(data)).toEqual({ ok: false });
    expect(read({ type: "action", id: "Not An Id" })).toEqual({ ok: false, id: "Not An Id", error: "invalid" });
  });

  it("drops a told message that does not fit", () => {
    const dropped: unknown[] = [
      { type: "open" },
      { type: "open", ref: 0 },
      { type: "open", ref: -3 },
      { type: "open", ref: 1.5 },
      { type: "open", ref: "12" },
      { type: "open", ref: 1, path: "C:/secret.png" },
      { type: "resize" },
      { type: "resize", height: 0 },
      { type: "resize", height: -10 },
      { type: "resize", height: Number.NaN },
      { type: "resize", height: Number.POSITIVE_INFINITY },
      { type: "resize", height: "400" },
      { type: "toast" },
      { type: "toast", text: "   " },
      { type: "toast", text: 5 },
      { type: "toast", text: "x".repeat(501) },
      { type: "toast", text: "hi", tone: "danger" },
      { type: "toast", text: "hi", action: "Undo" },
      { type: "escape", to: "x" },
    ];
    for (const data of dropped) expect(read(data)).toEqual({ ok: false });
  });

  it("answers limit to arguments or a payload past what Go takes", () => {
    expect(read({ type: "call", id: 1, op: "search", args: { query: "x".repeat(MAX_ARGS) } })).toEqual({
      ok: false,
      id: 1,
      error: "limit",
    });
    expect(read({ type: "tool", id: 1, name: "x", payload: "x".repeat(MAX_PAYLOAD) })).toEqual({
      ok: false,
      id: 1,
      error: "limit",
    });
    expect(read({ type: "tool", id: 1, name: "x", payload: "x".repeat(MAX_PAYLOAD - 2) }).ok).toBe(true);
  });
});

describe("weighed", () => {
  it("weighs JSON and refuses what JSON cannot say", () => {
    const ring: Record<string, unknown> = {};
    ring["self"] = ring;
    expect(weighed({ a: 1 }, 7)).toBe("ok");
    expect(weighed({ a: 1 }, 6)).toBe("limit");
    expect(weighed("ěě", 5)).toBe("limit"); // six bytes, as Go counts
    expect(weighed("ěě", 6)).toBe("ok");
    expect(weighed(undefined, 4)).toBe("ok");
    expect(weighed(ring, 100)).toBe("invalid");
    expect(weighed(1n, 100)).toBe("invalid");
    expect(weighed(() => 1, 100)).toBe("invalid");
  });
});

describe("heightWithin", () => {
  it("keeps a height between the block's least and the place's limit", () => {
    expect(heightWithin(420, 720)).toEqual({ height: 420, over: false });
    expect(heightWithin(10, 720)).toEqual({ height: 40, over: false });
    expect(heightWithin(720, 720)).toEqual({ height: 720, over: false });
    expect(heightWithin(980, 720)).toEqual({ height: 720, over: true });
    expect(heightWithin(2000, 2000)).toEqual({ height: 2000, over: false });
    expect(heightWithin(2600, 2000)).toEqual({ height: 2000, over: true });
    expect(heightWithin(5000, 9000)).toEqual({ height: 2000, over: true });
  });
});

/** An answer a test settles when it chooses. */
interface Waiting {
  settle: (answer: CanvasAnswer) => void;
  fail: () => void;
}

/** The ways of a test: every doing a mock, the asks held until settled, the clock the test's. */
function testWays(): {
  ways: BridgeWays;
  posted: ToComponent[];
  waiting: Waiting[];
  clock: { now: number };
  active: { now: boolean };
} {
  const posted: ToComponent[] = [];
  const waiting: Waiting[] = [];
  const clock = { now: 0 };
  const active = { now: true };
  const held = (): Promise<CanvasAnswer> =>
    new Promise<CanvasAnswer>((settle, reject) => waiting.push({ settle, fail: () => reject(new Error("gone")) }));
  const ways: BridgeWays = {
    call: vi.fn(held),
    tool: vi.fn(held),
    action: vi.fn(held),
    open: vi.fn(),
    resize: vi.fn(),
    toast: vi.fn(),
    escape: vi.fn(),
    post: (m) => void posted.push(m),
    now: () => clock.now,
    activated: () => active.now,
  };
  return { ways, posted, waiting, clock, active };
}

describe("a bridge", () => {
  it("hands each message to its way and answers an ask by its id", async () => {
    const { ways, posted, waiting } = testWays();
    const b = bridge(ways);
    b.take({ type: "call", id: 1, op: "file.detail", args: { ref: 7 } });
    b.take({ type: "tool", id: "t", name: "match-preview", payload: { item: "m1" } });
    b.take({ type: "action", id: "use", values: { item: "m1" } });
    b.take({ type: "open", ref: 7 });
    b.take({ type: "resize", height: 500 });
    b.take({ type: "toast", text: "Done" });
    expect(ways.call).toHaveBeenCalledWith("file.detail", { ref: 7 });
    expect(ways.tool).toHaveBeenCalledWith("match-preview", { item: "m1" });
    expect(ways.action).toHaveBeenCalledWith("use", { item: "m1" });
    expect(ways.open).toHaveBeenCalledWith(7);
    expect(ways.resize).toHaveBeenCalledWith(500);
    expect(ways.toast).toHaveBeenCalledWith("Done");
    expect(posted).toEqual([]);
    waiting[0]?.settle({ value: { name: "a.png" } });
    waiting[1]?.settle({ error: "denied" });
    waiting[2]?.fail();
    await flush();
    expect(posted).toEqual([
      { type: "reply", id: 1, value: { name: "a.png" } },
      { type: "reply", id: "t", error: "denied" },
      { type: "reply", id: "use", error: "failed" },
    ]);
  });

  it("answers invalid to an ask that does not fit, does nothing for it, and drops the rest", () => {
    const { ways, posted } = testWays();
    const b = bridge(ways);
    b.take({ type: "call", id: 3, op: "file.bytes", args: { ref: 7 } });
    b.take({ type: "open", ref: "7" });
    b.take({ type: "eval", code: "x" });
    b.take("call");
    expect(posted).toEqual([{ type: "reply", id: 3, error: "invalid" }]);
    expect(ways.call).not.toHaveBeenCalled();
    expect(ways.open).not.toHaveBeenCalled();
  });

  it("names any code Go does not know as failed", async () => {
    const { ways, posted, waiting } = testWays();
    const b = bridge(ways);
    b.take({ type: "call", id: 1, op: "search" });
    waiting[0]?.settle({ error: "extension_dialog_gone" });
    await flush();
    expect(posted).toEqual([{ type: "reply", id: 1, error: "failed" }]);
  });

  it("lets eight asks fly and answers limit to the ninth, until one lands", async () => {
    const { ways, posted, waiting } = testWays();
    const b = bridge(ways);
    for (let id = 1; id <= MAX_IN_FLIGHT + 1; id++) b.take({ type: "call", id, op: "search" });
    expect(ways.call).toHaveBeenCalledTimes(MAX_IN_FLIGHT);
    expect(posted).toEqual([{ type: "reply", id: MAX_IN_FLIGHT + 1, error: "limit" }]);
    waiting[0]?.settle({ value: 1 });
    await flush();
    b.take({ type: "tool", id: 99, name: "x" });
    expect(ways.tool).toHaveBeenCalledTimes(1);
  });

  it("does not run an ask whose id is still in flight", () => {
    const { ways, posted } = testWays();
    const b = bridge(ways);
    b.take({ type: "call", id: 1, op: "search" });
    b.take({ type: "call", id: 1, op: "tags.list" });
    expect(ways.call).toHaveBeenCalledTimes(1);
    expect(posted).toEqual([]);
  });

  it("takes twenty messages a second: an ask past it is answered limit, another message dropped", () => {
    const { ways, posted, clock } = testWays();
    const b = bridge(ways);
    for (let i = 0; i < MAX_A_SECOND; i++) b.take({ type: "resize", height: 100 + i });
    b.take({ type: "resize", height: 900 });
    b.take({ type: "toast", text: "again" });
    b.take({ type: "call", id: 5, op: "search" });
    b.take({ type: "call", id: 6, op: "nothing" });
    expect(ways.resize).toHaveBeenCalledTimes(MAX_A_SECOND);
    expect(ways.toast).not.toHaveBeenCalled();
    expect(ways.call).not.toHaveBeenCalled();
    expect(posted).toEqual([
      { type: "reply", id: 5, error: "limit" },
      { type: "reply", id: 6, error: "limit" },
    ]);
    clock.now = 1001;
    b.take({ type: "toast", text: "later" });
    expect(ways.toast).toHaveBeenCalledWith("later");
  });

  it("drops an open without the owner's activation in the frame", () => {
    const { ways, active } = testWays();
    const b = bridge(ways);
    active.now = false;
    b.take({ type: "open", ref: 7 });
    expect(ways.open).not.toHaveBeenCalled();
    active.now = true;
    b.take({ type: "open", ref: 8 });
    expect(ways.open).toHaveBeenCalledExactlyOnceWith(8);
  });

  it("takes a toast at most every two seconds and five a minute, and drops the rest", () => {
    const { ways, clock } = testWays();
    const b = bridge(ways);
    b.take({ type: "toast", text: "one" });
    clock.now = TOAST_GAP_MS - 1;
    b.take({ type: "toast", text: "too soon" });
    expect(ways.toast).toHaveBeenCalledTimes(1);
    for (let i = 1; i <= MAX_TOASTS_A_MINUTE; i++) {
      clock.now = i * TOAST_GAP_MS;
      b.take({ type: "toast", text: `toast ${i}` });
    }
    expect(ways.toast).toHaveBeenCalledTimes(MAX_TOASTS_A_MINUTE);
    expect(ways.toast).not.toHaveBeenCalledWith("too soon");
    expect(ways.toast).not.toHaveBeenCalledWith(`toast ${MAX_TOASTS_A_MINUTE}`);
    clock.now = 60_000;
    b.take({ type: "toast", text: "a minute on" });
    expect(ways.toast).toHaveBeenLastCalledWith("a minute on");
  });

  it("counts the messages that fit no shape too, and never holds Escape back", () => {
    const { ways } = testWays();
    const b = bridge(ways);
    for (let i = 0; i < MAX_A_SECOND; i++) b.take({ type: "junk" });
    b.take({ type: "open", ref: 1 });
    b.take({ type: "escape" });
    expect(ways.open).not.toHaveBeenCalled();
    expect(ways.escape).toHaveBeenCalledTimes(1);
  });

  it("closed, takes nothing more and drops the answer of an ask in flight", async () => {
    const { ways, posted, waiting } = testWays();
    const b = bridge(ways);
    b.take({ type: "call", id: 1, op: "file.preview", args: { ref: 7 } });
    b.close();
    waiting[0]?.settle({ value: new Blob(["x"]) });
    await flush();
    b.take({ type: "toast", text: "after" });
    b.take({ type: "escape" });
    expect(posted).toEqual([]);
    expect(ways.toast).not.toHaveBeenCalled();
    expect(ways.escape).not.toHaveBeenCalled();
  });
});
