import { describe, expect, it } from "vitest";
import { cached, choicesIn, dateIn, monthIn, numberIn, sizeIn, yearIn } from "./format";

describe("numbers", () => {
  it("groups digits the way the language does", () => {
    expect(numberIn("en", 150000)).toBe("150,000");
    expect(numberIn("de", 150000)).toBe("150.000");
  });
});

describe("sizes", () => {
  it("writes whole bytes", () => {
    expect(sizeIn("en", 0)).toBe("0 bytes");
    expect(sizeIn("en", 1)).toBe("1 byte");
    expect(sizeIn("en", 1023)).toBe("1,023 bytes");
  });

  it("steps by 1024 with one decimal", () => {
    expect(sizeIn("en", 1024)).toBe("1 kB");
    expect(sizeIn("en", 1536)).toBe("1.5 kB");
    expect(sizeIn("en", 5 * 1024 * 1024)).toBe("5 MB");
    expect(sizeIn("en", 3.25 * 1024 ** 3)).toBe("3.3 GB");
  });

  it("stops at the largest unit", () => {
    expect(sizeIn("en", 2048 * 1024 ** 4)).toBe("2,048 TB");
  });
});

describe("dates", () => {
  it("writes a day from Unix milliseconds", () => {
    const noon = new Date(2026, 10, 23, 12).getTime();
    expect(dateIn("en", noon)).toBe("Nov 23, 2026");
  });

  it("names the month and the year of a time, for the date groups", () => {
    const noon = new Date(2026, 9, 3, 12).getTime();
    expect(monthIn("en", noon)).toBe("October");
    expect(monthIn("de", noon)).toBe("Oktober");
    expect(yearIn("en", noon)).toBe("2026");
  });
});

describe("cached", () => {
  it("makes one formatter per locale", () => {
    let made = 0;
    const get = cached((locale) => ({ locale, n: ++made }));
    expect(get("en")).toBe(get("en"));
    expect(get("de").n).toBe(2);
  });
});

describe("choices", () => {
  it("joins with or, as the language does", () => {
    expect(choicesIn("en", [":"])).toBe(":");
    expect(choicesIn("en", [":", "?"])).toBe(": or ?");
    expect(choicesIn("en", [":", "?", "*"])).toBe(":, ?, or *");
  });
});
