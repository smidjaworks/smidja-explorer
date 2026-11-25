import { describe, expect, it } from "vitest";
import { size, sizes, step } from "./tilesize";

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
