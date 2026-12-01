// The review screen's own counts (ADR 0051 §4): an answer lowers its kind at
// once, Go's count as of the answer ends it, and an older count does not put
// the old number back.

import { describe, expect, it } from "vitest";
import type { ReviewCounts } from "./api";
import { answered, shown, took, type Held } from "./reviewcounts";

const counts = (more: Partial<ReviewCounts> = {}): ReviewCounts => ({
  suggested: 5,
  unsure: 2,
  conflicts: 1,
  newNames: 3,
  newNamesFromSites: 2,
  recheck: 0,
  total: 11,
  files: 7,
  waiting: 0,
  ...more,
});

const at = (asOf: number): Held => ({ served: counts(), asOf, own: [] });

describe("the review screen's own counts", () => {
  it("lowers the kind answered and the total at once", () => {
    const h = answered(at(4), { seq: 5, kind: "suggested", by: 3, fromSites: 0 });
    expect(shown(h)).toEqual(counts({ suggested: 2, total: 8 }));
  });

  it("keeps its own number until Go's count is as of the answer", () => {
    let h = answered(at(4), { seq: 6, kind: "suggested", by: 3, fromSites: 0 });
    h = took(h, counts(), 5);
    expect(shown(h).suggested).toBe(2);
    h = took(h, counts({ suggested: 2, total: 8, files: 5 }), 6);
    expect(h.own).toEqual([]);
    expect(shown(h)).toEqual(counts({ suggested: 2, total: 8, files: 5 }));
  });

  it("does not put the old number back for a count older than the one held", () => {
    let h = took(answered(at(4), { seq: 5, kind: "unsure", by: 2, fromSites: 0 }), counts({ unsure: 0, total: 9 }), 5);
    h = took(h, counts(), 4);
    expect(shown(h)).toEqual(counts({ unsure: 0, total: 9 }));
  });

  it("ignores an answer the counts held already count", () => {
    expect(answered(at(7), { seq: 7, kind: "suggested", by: 3, fromSites: 0 }).own).toEqual([]);
  });

  it("lowers new names and those from sites, and nothing below zero", () => {
    const h = answered(at(1), { seq: 2, kind: "unresolved", by: 5, fromSites: 1 });
    expect(shown(h)).toEqual(counts({ newNames: 0, newNamesFromSites: 1, total: 8 }));
  });
});
