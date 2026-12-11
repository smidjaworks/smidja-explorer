// The tokens hold together in both densities: a small control fits a row.

import { describe, expect, it } from "vitest";

/** tokens.css, as text. */
const css = Object.values(
  import.meta.glob<string>("./tokens.css", { query: "?raw", import: "default", eager: true }),
).join("");

/** The pixels a token is set to inside the block that starts with `selector`. */
function px(selector: string, token: string): number {
  const block = css.slice(css.indexOf(selector), css.indexOf("}", css.indexOf(selector)));
  const value = new RegExp(`--${token}:\\s*(\\d+)px`).exec(block)?.[1];
  if (value === undefined) throw new Error(`${token} not set in ${selector}`);
  return Number(value);
}

describe("tokens", () => {
  it("keeps a row at least as tall as a small control, Comfortable and Compact", () => {
    const small = px(":root {", "control-sm");
    expect(px(":root {", "row")).toBeGreaterThanOrEqual(small);
    expect(px(':root[data-spacing="compact"]', "row")).toBeGreaterThanOrEqual(small);
  });
});
