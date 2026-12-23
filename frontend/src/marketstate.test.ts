import { describe, expect, it } from "vitest";
import { itemFixture, sourceFixture } from "./test/fakeMarket";
import {
  cardState,
  failedOf,
  idOf,
  listingState,
  listingsOf,
  shownListings,
  sourceState,
  trustLevel,
} from "./marketstate";

const words = (l: { item: { title: Readonly<Record<string, string>>; about: Readonly<Record<string, string>> } }) => ({
  title: l.item.title["en"] ?? "",
  about: l.item.about["en"] ?? "",
});
const compare = (a: string, b: string): number => a.localeCompare(b);

describe("marketstate", () => {
  it("says a source's state in the order they win", () => {
    expect(sourceState(sourceFixture({ on: false, status: "not_open" }))).toBe("off");
    expect(sourceState(sourceFixture({ status: "not_open" }))).toBe("notOpen");
    expect(sourceState(sourceFixture({ status: "no_key" }))).toBe("noKey");
    expect(sourceState(sourceFixture({ status: "ready", failed: "signature", checkedMs: 5 }))).toBe("notSigned");
    expect(sourceState(sourceFixture({ status: "ready", failed: "expired" }))).toBe("outOfDate");
    expect(sourceState(sourceFixture({ status: "ready", failed: "kind" }))).toBe("refused");
    expect(sourceState(sourceFixture({ status: "ready", checkedMs: 5 }))).toBe("ready");
    expect(sourceState(sourceFixture({ status: "ready" }))).toBe("unread");
    expect(failedOf(sourceFixture({ status: "not_open" }))).toBeNull();
    expect(failedOf(sourceFixture({ status: "ready", failed: "bad_reply" }))).toBe("unreachable");
  });

  it("reads the index's levels as TrustMark draws them", () => {
    expect(trustLevel("verified-publisher")).toBe("verified");
    expect(trustLevel("reviewed")).toBe("reviewed");
    expect(trustLevel("something-new")).toBe("signed");
  });

  it("makes one card per extension, the first source winning, and works out how it stands", () => {
    const a = itemFixture({ source: "smidja", sourceName: "smidja marketplace", level: "reviewed" });
    const b = itemFixture();
    const c = itemFixture({
      name: "kana.tags",
      title: { en: "Tag translator" },
      publisher: { id: "kana", name: "Kana Works" },
    });
    const all = listingsOf([a, b, c]);
    expect(all).toHaveLength(2);
    expect(all[0]?.also.map((i) => i.sourceName)).toEqual(["smidja-explorer-extensions"]);
    expect(idOf(c)).toBe("tags");
    expect(listingState(a)).toBe("none");
    const own = { from: "smidja-explorer-extensions" };
    expect(listingState(itemFixture({ installed: "0.1.0", update: true, ...own }))).toBe("update");
    // Go says what is later: a source listing an older one offers no update.
    expect(listingState(itemFixture({ installed: "0.3.0", update: false, ...own }))).toBe("installed");
    expect(listingState(itemFixture({ installed: "0.2.0", from: "smidja-explorer-extensions" }))).toBe("installed");
    expect(listingState(itemFixture({ installed: "0.1.0", from: "" }))).toBe("installed");
    // A card's Status (board 207): revoked first, then below the least level, a newer app needed, as listingState.
    const from = "smidja-explorer-extensions";
    expect(
      cardState(itemFixture({ installed: "0.1.0", update: true, from, installedRevoked: true, belowLevel: true })),
    ).toBe("revoked");
    expect(cardState(itemFixture({ installed: "0.1.0", update: true, from, belowLevel: true, fits: false }))).toBe(
      "below",
    );
    expect(cardState(itemFixture({ fits: false }))).toBe("needs");
    expect(cardState(itemFixture({ installed: "0.2.0", from, belowLevel: true }))).toBe("installed");
    expect(cardState(itemFixture({ installed: "0.1.0", update: true, from }))).toBe("update");
    // Another publisher's extension has its ID: never offered as if nothing stood there.
    const taken = itemFixture({ takenBy: "kana.dead-links", belowLevel: true });
    expect(cardState(taken)).toBe("taken");
    const ask = { text: "", sort: "name" as const, from: "", installable: true };
    expect(shownListings(listingsOf([taken, c]), ask, words, compare).map((l) => l.item.name)).toEqual(["kana.tags"]);
    const q = { text: "", sort: "name" as const, from: "", installable: false };
    expect(shownListings(all, q, words, compare).map((l) => l.item.name)).toEqual(["smidja.dead-links", "kana.tags"]);
    expect(shownListings(all, { ...q, sort: "publisher" }, words, compare)[0]?.item.name).toBe("kana.tags");
    expect(shownListings(all, { ...q, text: "TRANSLATOR" }, words, compare)).toHaveLength(1);
    expect(shownListings(all, { ...q, from: "smidja-explorer-extensions" }, words, compare)).toHaveLength(2);
    expect(shownListings(all, { ...q, from: "smidja" }, words, compare)).toHaveLength(1);
  });
});
