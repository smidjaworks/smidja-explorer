// The page open in Browse (board 208): an answer for a page no longer open,
// or older than the newest read of it, is dropped with its README.

import { beforeEach, describe, expect, it, vi } from "vitest";
import type { MarketItemDetails } from "./api";
import { itemFixture } from "./test/fakeMarket";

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
