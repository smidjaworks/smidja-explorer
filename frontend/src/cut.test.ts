import { describe, expect, it } from "vitest";
import { isCut, titleWhenCut } from "./cut";

/** An element whose text is `text` pixels wide in a box `box` pixels wide. */
function sized(text: number, box: number): HTMLElement {
  const el = document.createElement("button");
  Object.defineProperty(el, "scrollWidth", { configurable: true, value: text });
  Object.defineProperty(el, "clientWidth", { configurable: true, value: box });
  return el;
}

describe("cut", () => {
  it("knows a text wider than its box is cut", () => {
    expect(isCut(sized(120, 80))).toBe(true);
    expect(isCut(sized(80, 80))).toBe(false);
  });

  it("gives a cut name its full text as a tooltip, and a name that fits none", () => {
    const el = sized(120, 80);
    titleWhenCut(el, "hatsune miku");
    expect(el.title).toBe("hatsune miku");
    Object.defineProperty(el, "clientWidth", { configurable: true, value: 160 });
    titleWhenCut(el, "hatsune miku");
    expect(el.hasAttribute("title")).toBe(false);
  });
});
