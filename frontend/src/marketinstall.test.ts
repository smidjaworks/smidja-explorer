// A download on an item's page (board 209): Try again after a stop asks for
// the version that stopped, and the row's size is the one Go told, else the
// one the item lists for that version.

import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Extension, ExtensionReview, MarketItemDetails } from "./api";
import { extensionFixture } from "./test/fakeExtensions";
import { itemFixture, reviewFixture } from "./test/fakeMarket";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const api = await import("./api");
const m = await import("./market");
const mi = await import("./marketinstall");
const d = await import("./extensiondialogs");
const v = await import("./extensionupdates");

/** A call whose answer is given later. */
function held<T>(): { promise: Promise<T>; answer: (v: T) => void } {
  let answer: (v: T) => void = () => undefined;
  const promise = new Promise<T>((resolve) => (answer = resolve));
  return { promise, answer };
}

/** Lets the calls under way answer. */
const settled = (): Promise<void> => new Promise((done) => setTimeout(done, 0));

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
    const at = { source: page.source, name: page.name, got: 0 };
    expect(mi.downloadOf(page, { ...at, version: "0.1.0", size: 0 })).toEqual({ version: "0.1.0", size: 1_000 });
    expect(mi.downloadOf(page, { ...at, version: "", size: 0 })).toEqual({ version: "0.2.0", size: 4_200_000 });
    expect(mi.downloadOf(page, { ...at, version: "0.1.0", size: 1_234 })).toEqual({ version: "0.1.0", size: 1_234 });
  });

  it("waits with its review while another dialog is open, and shows it once that one closes", async () => {
    const got = held<ExtensionReview>();
    vi.mocked(api.reviewMarketItem).mockReturnValueOnce(got.promise);
    const installed = mi.install(page.source, page.name);
    d.startRemove("other");
    got.answer(reviewFixture({ case: "update", installed: "0.1.0" }));
    await settled();
    expect(d.dialog.value?.kind).toBe("remove");
    expect(v.versionDialog.value).toBeNull();
    d.closeDialog();
    await installed;
    expect(v.versionDialog.value?.kind).toBe("update");
    v.closeVersionDialog();
  });

  it("says why another one cannot be installed while a download runs", async () => {
    const got = held<ExtensionReview>();
    vi.mocked(api.reviewMarketItem).mockReturnValueOnce(got.promise);
    const installed = mi.install(page.source, page.name);
    expect(mi.otherInstalling(page.source, page.name)).toBe(false);
    expect(mi.otherInstalling(page.source, "another")).toBe(true);
    got.answer(reviewFixture({ case: "update", installed: "0.1.0" }));
    await installed;
    expect(mi.otherInstalling(page.source, "another")).toBe(false);
    v.closeVersionDialog();
  });

  it("leaves a dialog opened while an update installs", async () => {
    const got = held<Extension>();
    v.openUpdate(reviewFixture({ case: "update" }), { source: page.source, name: page.name });
    vi.mocked(api.installMarketItem).mockReturnValueOnce(got.promise);
    const done = v.confirmUpdate();
    v.closeVersionDialog();
    v.startBack("other", "Other", "2.0.0", "1.0.0");
    got.answer(extensionFixture());
    await done;
    expect(v.versionDialog.value?.kind).toBe("back");
    v.closeVersionDialog();
  });
});
