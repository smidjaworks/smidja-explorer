import { describe, expect, it } from "vitest";
import type { SearchState, SortBy } from "./api";
import { none, type Filter } from "./filter";
import * as ord from "./order";
import * as scope from "./scope";

const library: scope.Place = { inLibrary: true, expanded: false };
const outside: scope.Place = { inLibrary: false, expanded: false };
const words = (text: string): Filter => ({ ...none, text });
const searched: SearchState = {
  active: true,
  words: true,
  colours: false,
  scope: "below",
  unknownTags: [],
  unknownBatches: [],
  unknownKinds: [],
  unknownColours: [],
  unknownSizes: [],
  size: { asked: false, unknown: 0, unread: 0, others: 0 },
  sentence: { ready: false, asked: false, reason: "", tooLong: false, images: 0, read: 0, sources: [], described: 0 },
  people: [],
  unknownPeople: [],
  unknownSites: [],
  unknownSequences: [],
  noMinus: [],
};

describe("where a search looks", () => {
  it("looks below the open folder by default, where the strip says, and sends nothing without a search", () => {
    expect(scope.scopeSent(words("golden"), library)).toBe("below");
    expect(scope.scopeSent({ ...words("golden"), scope: "folder" }, library)).toBe("folder");
    expect(scope.scopeSent({ ...none, scope: "library" }, library)).toBe("");
  });

  it("searches the whole library for a site or a batch, picked or typed", () => {
    const typed: Filter = {
      ...words("golden"),
      scope: "folder",
      terms: [{ key: "site", value: "pixiv", negated: false }],
    };
    expect(scope.forced(typed)).toBe(true);
    expect(scope.shownScope(typed)).toBe("library");
    expect(scope.scopeSent(typed, library)).toBe("library");
    expect(scope.shownScope({ ...words("golden"), batch: 7, scope: "folder" })).toBe("library");
    expect(scope.shownScope({ ...words("golden"), scope: "folder" })).toBe("folder");
  });

  it("outside the library matches names as the view does: the folder, or below it while expanded", () => {
    expect(scope.scopeSent({ ...words("golden"), scope: "library" }, outside)).toBe("folder");
    expect(scope.scopeSent(words("golden"), { inLibrary: false, expanded: true })).toBe("below");
  });

  it("shows the strip only while Go searched, in a library folder", () => {
    expect(scope.stripShown(searched, library)).toBe(true);
    expect(scope.stripShown(searched, outside)).toBe(false);
    expect(scope.stripShown({ ...searched, active: false }, library)).toBe(false);
  });

  it("lists the folder's own subfolders only while the files are its own", () => {
    expect(scope.listsOwnFolders(none, library)).toBe(true);
    expect(scope.listsOwnFolders({ ...words("golden"), scope: "folder" }, library)).toBe(true);
    expect(scope.listsOwnFolders(words("golden"), library)).toBe(false);
    expect(scope.listsOwnFolders(words("golden"), outside)).toBe(true);
  });
});

describe("best match", () => {
  const order: readonly SortBy[] = [{ key: "name", ascending: true }];

  it("goes first while picked, the folder's keys breaking its ties", () => {
    expect(ord.listedOrder(order, true)).toEqual([{ key: "match", ascending: false }, ...order]);
    expect(ord.listedOrder(order, false)).toEqual([...order]);
  });

  it("falls back to the folder's order once no words are searched", () => {
    expect(ord.keepsBestMatch(true, true)).toBe(true);
    expect(ord.keepsBestMatch(true, false)).toBe(false);
    expect(ord.firstShownKey(order, true)).toBeUndefined();
    expect(ord.firstShownKey(order, false)).toBe("name");
  });
});
