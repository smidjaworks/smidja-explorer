// The page open in Browse (board 208): an answer for a page no longer open,
// or older than the newest read of it, is dropped with its README.

import { beforeEach, describe, expect, it, vi } from "vitest";
import type { MarketItemDetails, MarketState } from "./api";
import { controlsOf } from "./test/fakeApi";
import { itemFixture, sourceFixture } from "./test/fakeMarket";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const api = await import("./api");
const m = await import("./market");

/** A page's details, as Go answers. */
const details = (name: string, version = "1.0.0"): MarketItemDetails => {
  const i = itemFixture({ name, version, readme: true });
  return { ...i, versions: [i] };
};

/** A call whose answer is given later. */
function held<T>(): { promise: Promise<T>; answer: (v: T) => void } {
  let answer: (v: T) => void = () => undefined;
  const promise = new Promise<T>((resolve) => (answer = resolve));
  return { promise, answer };
}

beforeEach(() => m.resetMarket());

describe("market page", () => {
  it("drops the answer for a page opened before the one now open", async () => {
    const first = held<MarketItemDetails>();
    const second = held<MarketItemDetails>();
    vi.mocked(api.marketItem).mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);
    const a = m.openItem("s", "alpha");
    const b = m.openItem("s", "beta");
    second.answer(details("beta"));
    await b;
    first.answer(details("alpha"));
    await a;
    expect(m.item.value?.name).toBe("beta");
    expect(api.marketReadme).toHaveBeenCalledTimes(1);
    expect(api.marketReadme).toHaveBeenLastCalledWith(expect.anything(), "beta", "1.0.0");
  });

  it("drops a reload of a page that is no longer open", async () => {
    vi.mocked(api.marketItem).mockResolvedValueOnce(details("beta"));
    await m.openItem("s", "beta");
    const late = held<MarketItemDetails>();
    vi.mocked(api.marketItem).mockReturnValueOnce(late.promise);
    const reload = m.reloadItem("s", "alpha");
    late.answer(details("alpha"));
    expect(await reload).toBe(false);
    expect(m.item.value?.name).toBe("beta");
  });

  it("drops a read under way once the page is left", async () => {
    const late = held<MarketItemDetails>();
    vi.mocked(api.marketItem).mockReturnValueOnce(late.promise);
    const open = m.openItem("s", "alpha");
    await m.backToList();
    late.answer(details("alpha"));
    await open;
    expect(m.item.value).toBeNull();
  });
});

describe("Discover's reads of the sources", () => {
  it("are of those added or switched on since the last, when it opens, never at once", async () => {
    const one = sourceFixture({ id: "one", status: "ready" });
    const two = sourceFixture({ id: "two", status: "ready" });
    const market = controlsOf(api).market;
    const asked = (): string[] => vi.mocked(api.refreshMarket).mock.calls.map((c) => c[0]);
    vi.mocked(api.refreshMarket).mockClear();
    market({ on: true, sources: [one, { ...two, on: false }] });
    await m.openSegment("discover");
    expect(asked()).toEqual([""]);
    await m.switchSource("two", true);
    expect(asked()).toEqual([""]);
    await m.openSegment("installed");
    await m.openSegment("discover");
    expect(asked()).toEqual(["", "two"]);
    await m.openSegment("discover");
    expect(asked()).toEqual(["", "two"]);
    market({ sources: [one] });
    await m.loadState();
    market({ sources: [one, two] }); // removed, and added again
    await m.openSegment("discover");
    expect(asked()).toEqual(["", "two", "two"]);
  });

  it("are none when the switch is turned on elsewhere, with Discover the view chosen last", async () => {
    vi.mocked(api.refreshMarket).mockClear();
    controlsOf(api).market({ on: false, sources: [sourceFixture({ status: "ready" })] });
    await m.openSegment("discover");
    await m.switchMarket(true); // the Extensions tab is not on screen: this is Settings
    expect(api.refreshMarket).not.toHaveBeenCalled();
    await m.readDiscover();
    expect(api.refreshMarket).toHaveBeenCalledTimes(1);
  });
});

describe("market refusals and reads", () => {
  it("keeps a change's refusal while the lists are read well, until it is closed", async () => {
    vi.mocked(api.switchMarketSource).mockRejectedValueOnce(new Error("refused"));
    await m.switchSource("s", true);
    expect(m.refused.value?.message).toBe("refused");
    await m.openSegment("installed");
    await m.openItem("s", "alpha");
    expect(m.refused.value?.message).toBe("refused");
    m.dismiss();
    expect(m.refused.value).toBeNull();
  });

  it("keeps why a read failed apart from the refusals, until that read works", async () => {
    vi.mocked(api.marketState).mockRejectedValueOnce(new Error("no library"));
    await m.loadState();
    expect(m.refused.value).toBeNull();
    expect(m.failed.value?.message).toBe("no library");
    await m.loadState();
    expect(m.failed.value).toBeNull();
    vi.mocked(api.marketItem).mockRejectedValueOnce(new Error("no item"));
    await m.openItem("s", "alpha");
    expect(m.itemFailed.value?.message).toBe("no item");
    expect(m.refused.value).toBeNull();
  });

  it("takes the newest read of the switch and the sources, whichever answers last", async () => {
    const first = held<MarketState>();
    const second = held<MarketState>();
    vi.mocked(api.marketState).mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);
    const a = m.loadState();
    const b = m.loadState();
    second.answer({ on: true, daily: false, sources: [] });
    await b;
    first.answer({ on: false, daily: false, sources: [] });
    await a;
    expect(m.state.value?.on).toBe(true);
  });
});
