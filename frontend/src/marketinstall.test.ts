// A download on an item's page (board 209): Try again after a stop asks for
// the version that stopped, and the row's size is the one Go told, else the
// one the item lists for that version.

import { beforeEach, describe, expect, it, vi } from "vitest";
import type { MarketItemDetails } from "./api";
import { itemFixture } from "./test/fakeMarket";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const api = await import("./api");
const m = await import("./market");
const mi = await import("./marketinstall");

const older = itemFixture({ version: "0.1.0", size: 1_000 });
const page: MarketItemDetails = { ...itemFixture(), versions: [itemFixture(), older] };
const unreachable = { cause: { code: "unavailable", reason: "market_unreachable", message: "no answer" } };

beforeEach(() => {
  m.resetMarket();
  mi.dropFailed();
  m.item.value = page;
});

describe("market install", () => {
  it("tries again with the version that stopped short", async () => {
    vi.mocked(api.reviewMarketItem).mockRejectedValueOnce(unreachable);
    await mi.install(page.source, page.name, "0.1.0");
    const f = mi.failed.value;
    expect(f?.version).toBe("0.1.0");
    vi.mocked(api.reviewMarketItem).mockRejectedValueOnce(unreachable);
    await mi.install(page.source, page.name, f?.version);
    expect(api.reviewMarketItem).toHaveBeenLastCalledWith(page.source, page.name, "0.1.0");
  });

  it("shows the size Go told, else the one listed for the version downloaded", () => {
    const d = { source: page.source, name: page.name, got: 0 };
    expect(mi.downloadOf(page, { ...d, version: "0.1.0", size: 0 })).toEqual({ version: "0.1.0", size: 1_000 });
    expect(mi.downloadOf(page, { ...d, version: "", size: 0 })).toEqual({ version: "0.2.0", size: 4_200_000 });
    expect(mi.downloadOf(page, { ...d, version: "0.1.0", size: 1_234 })).toEqual({ version: "0.1.0", size: 1_234 });
  });
});
