import { describe, expect, it } from "vitest";
import tokens from "./tokens.json";
import {
  BREAK_BROAD,
  BREAK_MEDIUM,
  BREAK_NARROW,
  BREAK_WIDE,
  COLUMN_LG,
  COLUMN_MD,
  COLUMN_XL,
  DIALOG_WIDE,
} from "./widths";

/** Every token with a name and a value, at any depth of tokens.json. */
function named(node: unknown): { name: unknown; value: unknown }[] {
  if (Array.isArray(node)) return node.flatMap(named);
  if (typeof node !== "object" || node === null) return [];
  const own = "name" in node && "value" in node ? [{ name: node.name, value: node.value }] : [];
  return [...own, ...Object.values(node).flatMap(named)];
}

/** The value of a token in px, as a number. */
function px(name: string): number {
  const token = named(tokens).find((t) => t.name === name);
  if (!token) throw new Error(`no token ${name}`);
  return Number.parseInt(String(token.value), 10);
}

describe("the widths a popover or a dialog takes", () => {
  it("are the tokens'", () => {
    expect(COLUMN_MD).toBe(px("column-md"));
    expect(COLUMN_LG).toBe(px("column-lg"));
    expect(COLUMN_XL).toBe(px("column-xl"));
    expect(DIALOG_WIDE).toBe(px("dialog-wide"));
  });
});

describe("the breakpoints a view measures itself against", () => {
  it("are the tokens'", () => {
    const at = (name: string): number =>
      Number.parseInt(tokens.breakpoint.tokens.find((t) => t.name === name)?.value ?? "", 10);
    expect(BREAK_NARROW).toBe(at("narrow"));
    expect(BREAK_MEDIUM).toBe(at("medium"));
    expect(BREAK_WIDE).toBe(at("wide"));
    expect(BREAK_BROAD).toBe(at("broad"));
  });
});
