import { describe, expect, it } from "vitest";
import { cx, has } from "./cx";

describe("cx", () => {
  it("joins the names with one space", () => {
    expect(cx("a", "b", "c")).toBe("a b c");
  });

  it("leaves out what is not set", () => {
    const on = (flag: boolean): string | false => flag && "b";
    expect(cx("a", on(false), null, undefined, "", "c")).toBe("a c");
    expect(cx("a", on(true))).toBe("a b");
  });

  it("gives an empty string for nothing", () => {
    expect(cx()).toBe("");
    expect(cx(false, null, undefined)).toBe("");
  });
});

describe("has", () => {
  it("is true for a zero count and for text", () => {
    expect(has(0)).toBe(true);
    expect(has(12)).toBe(true);
    expect(has("x")).toBe(true);
  });

  it("is false for an empty string and for no value", () => {
    expect(has("")).toBe(false);
    expect(has(null)).toBe(false);
    expect(has(undefined)).toBe(false);
  });
});
