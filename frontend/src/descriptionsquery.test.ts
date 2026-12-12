// What the Descriptions tab lists (board 96): when a When starts, and the
// choices kept between runs, only those it knows read back.

import { describe, expect, it, vi } from "vitest";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("descriptionsquery", () => {
  it("starts Today at midnight and the last 7 days a week back", async () => {
    const { sinceOf } = await import("./descriptionsquery");
    const now = new Date(2026, 11, 3, 15, 30).getTime();
    expect(sinceOf("any", now)).toBe(0);
    expect(sinceOf("today", now)).toBe(new Date(2026, 11, 3).getTime());
    expect(sinceOf("week", now)).toBe(now - 7 * 86_400_000);
  });

  it("keeps its choices, not the text, and reads back only what it knows", async () => {
    const { DEFAULT, keptOf, queryFrom } = await import("./descriptionsquery");
    const kept = keptOf({ ...DEFAULT, by: "meaning", show: "failed", text: "dragon" });
    expect(queryFrom(kept)).toMatchObject({ by: "meaning", show: "failed", text: "" });
    expect(queryFrom('{"by":"sideways","show":7}')).toMatchObject({ by: "words", show: "described" });
    expect(queryFrom("not json")).toBeNull();
  });
});
