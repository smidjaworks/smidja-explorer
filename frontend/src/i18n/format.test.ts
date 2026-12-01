import { describe, expect, it } from "vitest";
import {
  cached,
  clockIn,
  dayRangeIn,
  durationIn,
  longDayIn,
  momentIn,
  weekdayIn,
  choicesIn,
  dateIn,
  monthIn,
  monthYearIn,
  numberIn,
  percentIn,
  shortDateTimeIn,
  sizeIn,
  spanIn,
  yearIn,
} from "./format";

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

  it("names a month with its year, for the month groups of the batches", () => {
    expect(monthYearIn("en", new Date(2026, 11, 1).getTime())).toBe("December 2026");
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

describe("spans, short times and shares", () => {
  const start = new Date(2026, 10, 26, 14, 2).getTime();
  const end = new Date(2026, 10, 26, 14, 12).getTime();

  it("writes the day of a span once when both ends fall on it", () => {
    const span = spanIn("en", start, end);
    expect(span.match(/2026/g)).toHaveLength(1);
    expect(span).toContain("2:02");
    expect(span).toContain("2:12");
  });

  it("writes one moment when the span has no length", () => {
    expect(spanIn("en", start, start)).toBe(spanIn("en", start, start - 1));
    expect(spanIn("en", start, start)).not.toContain("–");
  });

  it("writes a day and a time without the year", () => {
    const short = shortDateTimeIn("en", start);
    expect(short).toContain("Nov 26");
    expect(short).not.toContain("2026");
  });

  it("writes a share as a whole percentage", () => {
    expect(percentIn("en", 0.9)).toBe("90%");
    expect(percentIn("en", 0.955)).toBe("96%");
  });
});

describe("the file log's times", () => {
  const at = new Date(2026, 11, 1, 14, 22, 7, 418).getTime();

  it("writes a time to the second, and a moment to the millisecond", () => {
    expect(clockIn("en-GB", at)).toBe("14:22:07");
    expect(momentIn("en-GB", at)).toContain("1 December 2026");
    expect(momentIn("en-GB", at)).toContain("14:22:07.418");
  });

  it("writes a day with its year, or by its weekday", () => {
    expect(longDayIn("en-GB", at)).toBe("1 December 2026");
    expect(weekdayIn("en-GB", new Date(2026, 10, 28).getTime())).toBe("Saturday 28 November");
  });

  it("writes a range of days with the year once", () => {
    const range = dayRangeIn("en-GB", new Date(2026, 10, 24).getTime(), at);
    expect(range.match(/2026/g)).toHaveLength(1);
    expect(range).toContain("24");
    expect(dayRangeIn("en-GB", at, at)).toBe("1 December 2026");
  });

  it("writes how long it took in milliseconds, seconds or minutes", () => {
    expect(durationIn("en", 41)).toBe("41 ms");
    expect(durationIn("en", 4100)).toBe("4.1 sec");
    expect(durationIn("en", 150_000)).toBe("2.5 min");
  });
});
