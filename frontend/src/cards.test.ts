// What a card says under its picture (board 115): pixels, type and bytes on
// one line, then the date of the sort's first date field.

import { describe, expect, it, vi } from "vitest";
import { cardDate, cardDateKey, cardFacts } from "./cards";
import { dupRow } from "./test/fakeDuplicates";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const row = { ...dupRow(1, "dusk_knight.jpg", 1_900_000), width: 2400, height: 1800 };

describe("a card's words", () => {
  it("say the pixels, the type and the bytes on one line, without the pixels while they are not known", () => {
    expect(cardFacts(row)).toBe("2,400 × 1,800 · JPG · 1.8 MB");
    expect(cardFacts({ ...row, width: 0, height: 0 })).toBe("JPG · 1.8 MB");
  });

  it("say the date of the sort's first date field, else when the file was added", () => {
    expect(cardDateKey([{ key: "name", ascending: true }])).toBe("created");
    expect(
      cardDateKey([
        { key: "size", ascending: true },
        { key: "modified", ascending: false },
      ]),
    ).toBe("modified");
    const dated = { ...row, createdMs: Date.UTC(2026, 11, 2, 12), modifiedMs: Date.UTC(2026, 10, 28, 12) };
    expect(cardDate(dated, [])).toMatch(/^Added .*2026$/);
    expect(cardDate(dated, [{ key: "modified", ascending: false }])).toMatch(/^Changed .*2026$/);
    expect(cardDate({ ...dated, modifiedMs: 0 }, [{ key: "modified", ascending: false }])).toBe("");
  });
});
