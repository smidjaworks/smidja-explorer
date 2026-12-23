// Review all on Updates (board 210): an update refused while installing
// drops the downloads of the rest, and a Review all cancelled meanwhile
// writes nothing into the one opened after it; an update installed since
// the check, and all of them with the marketplace off, wait no more.

import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Extension, ExtensionReview, MarketUpdate } from "./api";
import { controlsOf } from "./test/fakeApi";
import { extensionFixture } from "./test/fakeExtensions";
import { reviewFixture } from "./test/fakeMarket";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const api = await import("./api");
const list = await import("./extensionlist");
const m = await import("./market");
const mu = await import("./marketupdates");
const ra = await import("./marketreviewall");

const update = (name: string): MarketUpdate => ({
  id: name,
  name,
  source: "s",
  installed: "0.1.0",
  version: "0.2.0",
  level: "signed",
  title: { en: name },
  waits: "",
  requires: "",
  asksMore: [],
  newKey: false,
  notes: [],
});

/** A call whose answer is given later. */
function held<T>(): { promise: Promise<T>; answer: (v: T) => void } {
  let answer: (v: T) => void = () => undefined;
  const promise = new Promise<T>((resolve) => (answer = resolve));
  return { promise, answer };
}

/** The extensions installed, by ID with their versions. */
function installed(versions: Readonly<Record<string, string>>): void {
  const extensions = Object.entries(versions).map(([id, version]) => extensionFixture({ id, version }));
  list.list.value = { on: true, extensions, notice: null, profile: [], minLevel: "any" };
}

beforeEach(async () => {
  await ra.cancelReviewAll();
  vi.mocked(api.cancelMarketItem).mockClear();
  vi.mocked(api.reviewMarketItem).mockClear();
  vi.mocked(api.installMarketItem).mockClear();
  m.resetMarket();
  controlsOf(api).market({ on: true });
  list.list.value = null;
  mu.updates.value = { updates: [update("a"), update("b"), update("c")], read: { sources: [], revoked: [] } };
});

describe("Review all", () => {
  it("drops the downloads left when an install is refused", async () => {
    await ra.startReviewAll();
    vi.mocked(api.installMarketItem).mockRejectedValueOnce(new Error("refused"));
    await ra.confirmReviewAll();
    expect(vi.mocked(api.cancelMarketItem).mock.calls.map((c) => c[1])).toEqual(["a", "b", "c"]);
    expect(ra.reviewAll.value).toBeNull();
  });

  it("lets a loop cancelled meanwhile write nothing into the Review all opened after it", async () => {
    const first = held<ExtensionReview>();
    vi.mocked(api.reviewMarketItem).mockReturnValueOnce(first.promise);
    const old = ra.startReviewAll();
    await ra.cancelReviewAll();
    const second = held<ExtensionReview>();
    vi.mocked(api.reviewMarketItem).mockReturnValueOnce(second.promise);
    const fresh = ra.startReviewAll();
    vi.mocked(api.cancelMarketItem).mockClear();
    first.answer(reviewFixture());
    await old;
    expect(ra.reviewAll.value?.done).toBe(0);
    expect(ra.reviewAll.value?.busy).toBe(true);
    expect(api.cancelMarketItem).not.toHaveBeenCalled(); // the new one holds a's download now
    second.answer(reviewFixture());
    await fresh;
    expect(ra.reviewAll.value?.done).toBe(3);
    expect(ra.reviewAll.value?.busy).toBe(false);
  });

  it("installs no more once it was cancelled while it installed", async () => {
    await ra.startReviewAll();
    const first = held<Extension>();
    vi.mocked(api.installMarketItem).mockClear();
    vi.mocked(api.installMarketItem).mockReturnValueOnce(first.promise);
    const done = ra.confirmReviewAll();
    await ra.cancelReviewAll();
    first.answer(extensionFixture());
    await done;
    expect(vi.mocked(api.installMarketItem).mock.calls.map((c) => c[1])).toEqual(["a"]);
  });

  it("takes none installed since the check, as the page and the alerts do", async () => {
    installed({ a: "0.2.0", b: "0.1.0" }); // a updated since, c removed
    expect(mu.waiting.value.map((u) => u.id)).toEqual(["b"]);
    expect(mu.listedUpdate("a")).toBe("");
    expect(mu.listedUpdate("b")).toBe("0.2.0");
    await ra.startReviewAll();
    expect(vi.mocked(api.reviewMarketItem).mock.calls.map((c) => c[1])).toEqual(["b"]);
  });

  it("puts no version over itself: one Go finds the same is dropped, not installed", async () => {
    vi.mocked(api.reviewMarketItem).mockResolvedValueOnce(reviewFixture({ case: "same" }));
    await ra.startReviewAll();
    await ra.confirmReviewAll();
    expect(vi.mocked(api.installMarketItem).mock.calls.map((c) => c[1])).toEqual(["b", "c"]);
    expect(vi.mocked(api.cancelMarketItem).mock.calls.map((c) => c[1])).toEqual(["a"]);
  });
});

describe("the updates waiting", () => {
  it("are none while the marketplace is off", async () => {
    installed({ a: "0.1.0" });
    m.state.value = { on: true, daily: false, sources: [] };
    expect(mu.waitingOffered.value).toHaveLength(1);
    m.state.value = { on: false, daily: false, sources: [] };
    expect(mu.waiting.value).toEqual([]);
    expect(mu.listedUpdate("a")).toBe("");
  });
});
