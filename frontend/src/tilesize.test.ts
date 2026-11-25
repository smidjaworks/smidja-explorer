import { describe, expect, it } from "vitest";
import { size, sizes, step, wantsLarge } from "./tilesize";

describe("tilesize", () => {
  it("steps through the sizes and stops at either end", () => {
    size.value = 168;
    step(1);
    expect(size.value).toBe(240);
    for (const _ of sizes) step(1);
    expect(size.value).toBe(320);
    for (const _ of sizes) step(-1);
    expect(size.value).toBe(120);
  });
});

describe("wantsLarge", () => {
  it("asks for the large thumbnail only once the picture in device pixels passes the normal size", () => {
    expect(wantsLarge(168, 1, 384)).toBe(false);
    expect(wantsLarge(320, 1, 384)).toBe(false);
    expect(wantsLarge(240, 1.5, 384)).toBe(false); // 360 device pixels
    expect(wantsLarge(320, 1.5, 384)).toBe(true); // 480
    expect(wantsLarge(168, 2, 384)).toBe(false); // 336
    expect(wantsLarge(240, 2, 384)).toBe(true); // 480
    expect(wantsLarge(192, 2, 384)).toBe(false); // exactly the normal size
    expect(wantsLarge(320, 1, 256)).toBe(true); // a smaller setting
    expect(wantsLarge(240, 2, 512)).toBe(false); // a larger one
  });
});
