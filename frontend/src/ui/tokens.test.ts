// The tokens hold together: a small control fits a row, and Compact (board 154)
// changes only the picture grids' spacing, never a row, a panel or Settings.

import { describe, expect, it } from "vitest";

/** tokens.css, as text. */
const css = Object.values(
  import.meta.glob<string>("./tokens.css", { query: "?raw", import: "default", eager: true }),
).join("");

/** The text of the block that starts with `selector`. */
const block = (selector: string): string => css.slice(css.indexOf(selector), css.indexOf("}", css.indexOf(selector)));

/** The pixels a token is set to inside the block that starts with `selector`. */
function px(selector: string, token: string): number {
  const value = new RegExp(`--${token}:\\s*(\\d+)px`).exec(block(selector))?.[1];
  if (value === undefined) throw new Error(`${token} not set in ${selector}`);
  return Number(value);
}

describe("tokens", () => {
  it("keeps a row at least as tall as a small control", () => {
    expect(px(":root {", "row")).toBeGreaterThanOrEqual(px(":root {", "control-sm"));
  });

  it("sets only the grid spacing tokens in Compact", () => {
    const set = [...block(':root[data-spacing="compact"]').matchAll(/--([\w-]+):/g)].map((m) => m[1]);
    expect(set).toEqual(["grid-gap", "tile-gap", "under-name", "name-leading", "tile-lines", "tag-lines"]);
  });
});
