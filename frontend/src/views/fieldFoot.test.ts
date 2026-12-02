// The foot a list floats at: under the field, and under its floating error
// or hint while it shows one, so the two never meet.

import { describe, expect, it } from "vitest";
import { footOf } from "./fieldFoot";

/** An element whose box is the rectangle given. */
function boxed<T extends HTMLElement>(el: T, left: number, top: number, bottom: number): T {
  el.getBoundingClientRect = () => DOMRect.fromRect({ x: left, y: top, width: 200, height: bottom - top });
  return el;
}

describe("footOf", () => {
  it("is under the field's left edge", () => {
    const field = boxed(document.createElement("div"), 30, 10, 42);
    expect(footOf(field)).toEqual({ x: 30, y: 46 });
  });

  it("is under the error that floats under the field", () => {
    const field = boxed(document.createElement("div"), 30, 10, 42);
    const error = boxed(document.createElement("span"), 30, 44, 64);
    error.className = "ap-field__error";
    field.append(error);
    expect(footOf(field)).toEqual({ x: 30, y: 68 });
  });

  it("is the corner of the window without a field", () => {
    expect(footOf(null)).toEqual({ x: 0, y: 0 });
  });
});
