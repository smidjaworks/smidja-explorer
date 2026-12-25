import { describe, expect, it } from "vitest";
import {
  compareIn,
  bindingParts,
  cached,
  keyPartsIn,
  clockIn,
  dayRangeIn,
  durationIn,
  languageNameIn,
  durationParts,
  longDayIn,
  momentIn,
  weekdayIn,
  choicesIn,
  dateIn,
  monthIn,
  monthYearIn,
  numberIn,
  percentIn,
  readDayIn,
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

  it.each(["en", "en-GB", "cs"])("reads every day back as it writes it, in %s", (locale) => {
    for (let month = 0; month < 12; month++)
      for (const day of [1, 5, 12, 24, 28]) {
        const ms = new Date(2026, month, day).getTime();
        expect(readDayIn(locale, longDayIn(locale, ms))).toBe(ms);
      }
  });

  it("reads a day typed in the language's order, by a month's name or the year first, and nothing else", () => {
    const fifth = new Date(2026, 10, 5).getTime();
    for (const text of [
      "5. 11. 2026",
      "5.11.2026",
      "5. listopadu 2026",
      "5 LISTOPAD 2026",
      "5. lis 2026",
      " 2026-11-05 ",
    ])
      expect(readDayIn("cs", text)).toBe(fifth);
    expect(readDayIn("cs", "24. 11. 2026")).toBe(new Date(2026, 10, 24).getTime());
    for (const text of ["11/5/2026", "5 November 2026", "Nov 5, 2026", "2026-11-05"])
      expect(readDayIn("en", text)).toBe(fifth);
    expect(readDayIn("en-GB", "5/11/2026")).toBe(fifth);
    expect(readDayIn("cs", "15. červen 2026")).toBe(new Date(2026, 5, 15).getTime());
    expect(readDayIn("cs", "15. červenec 2026")).toBe(new Date(2026, 6, 15).getTime());
    const none = [
      "",
      "2026-02-30",
      "30. 2. 2026",
      "0. 11. 2026",
      "5. 11.",
      "5. 11. 26",
      "5. čer 2026",
      "5 May 2026",
      "zítra",
    ];
    for (const text of none) expect(readDayIn("cs", text)).toBeNull();
  });

  it("writes a range of days with the year once", () => {
    const range = dayRangeIn("en-GB", new Date(2026, 10, 24).getTime(), at);
    expect(range.match(/2026/g)).toHaveLength(1);
    expect(range).toContain("24");
    expect(dayRangeIn("en-GB", at, at)).toBe("1 December 2026");
  });

  // Board 101's table: a span, as a time left and as a time taken.
  const SPANS: readonly (readonly [number, string, string])[] = [
    [850, "1 s", "850 ms"],
    [1420, "2 s", "1.4 s"],
    [44_600, "45 s", "45 s"],
    [(51 * 60 + 20) * 1000, "52 min", "51 min"],
    [2 * 3600_000, "2 h", "2 h"],
    [(111 * 60 + 40) * 1000, "1 h 52 min", "1 h 52 min"],
    [(26 * 60 + 5) * 60_000, "1 d 3 h", "1 d 2 h"],
  ];
  const words = {
    unit: (unit: string, value: number): string => `${value} ${unit}`,
    both: (larger: string, smaller: string): string => `${larger} ${smaller}`,
  };

  it("writes a span in its two largest units, a time left rounded up and a time taken to the nearest", () => {
    for (const [ms, left, taken] of SPANS) {
      expect(durationIn(ms, "left", words)).toBe(left);
      expect(durationIn(ms, "taken", words)).toBe(taken);
    }
  });

  it("keeps a tenth only under ten seconds taken, and moves up a unit when rounding reaches the next", () => {
    expect(durationParts(9960, "taken")).toEqual([{ unit: "s", value: 10 }]);
    expect(durationParts(999.6, "taken")).toEqual([{ unit: "s", value: 1 }]);
    expect(durationParts(59_600, "taken")).toEqual([{ unit: "min", value: 1 }]);
    expect(durationParts(59_001, "left")).toEqual([{ unit: "min", value: 1 }]);
    expect(durationParts(59.5 * 60_000, "taken")).toEqual([{ unit: "h", value: 1 }]);
    expect(durationParts(23.99 * 3600_000, "left")).toEqual([{ unit: "d", value: 1 }]);
    expect(durationParts(-5, "taken")).toEqual([{ unit: "ms", value: 0 }]);
  });
});

describe("languageNameIn", () => {
  it("names a language in the language asked, and keeps a tag it cannot read", () => {
    expect(languageNameIn("en", "en-GB")).toBe("English (United Kingdom)");
    expect(languageNameIn("cs", "cs")).toBe("čeština");
    expect(languageNameIn("en", "not a tag!")).toBe("not a tag!");
  });
});

describe("the keys of a binding", () => {
  const names: Readonly<Record<string, string>> = {
    ctrl: "Ctrl",
    shift: "Shift",
    up: "Nahoru",
    esc: "Esc",
    space: "Mezerník",
  };
  const name = (code: string): string | undefined => names[code];

  it("cuts a binding into what is held and the key, which may be + or a space", () => {
    expect(bindingParts("ctrl+shift+c")).toEqual(["ctrl", "shift", "c"]);
    expect(bindingParts("alt+shift+Enter")).toEqual(["alt", "shift", "Enter"]);
    expect(bindingParts("ctrl++")).toEqual(["ctrl", "+"]);
    expect(bindingParts("ctrl+ ")).toEqual(["ctrl", " "]);
    expect(bindingParts("+")).toEqual(["+"]);
    expect(bindingParts("F5")).toEqual(["F5"]);
  });

  it("names each key as the language does, a letter in capitals, any other key by its own name", () => {
    expect(keyPartsIn("ctrl+shift+c", name)).toEqual(["Ctrl", "Shift", "C"]);
    expect(keyPartsIn("alt+ArrowUp", name)).toEqual(["alt", "Nahoru"]);
    expect(keyPartsIn("Escape", name)).toEqual(["Esc"]);
    expect(keyPartsIn("ctrl+ ", name)).toEqual(["Ctrl", "Mezerník"]);
    expect(keyPartsIn("F11", name)).toEqual(["F11"]);
    expect(keyPartsIn("ctrl+,", name)).toEqual(["Ctrl", ","]);
    expect(keyPartsIn("−", name)).toEqual(["−"]);
  });
});

describe("compareIn", () => {
  it("sorts names as the language does", () => {
    expect(["Dora", "Čenek", "Cyril"].sort((a, b) => compareIn("cs", a, b))).toEqual(["Cyril", "Čenek", "Dora"]);
    expect(["b", "A", "a"].sort((a, b) => compareIn("en", a, b))).toEqual(["a", "A", "b"]);
  });
});
