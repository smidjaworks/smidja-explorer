import { describe, expect, it } from "vitest";

// jsdom lays nothing out, so the rules are read from the stylesheet.
const css = Object.values(
  import.meta.glob<string>("./components.css", { query: "?raw", import: "default", eager: true }),
).join("");

describe("components.css", () => {
  it("gives each component's own class one rule, so two components never share a name and take each other's look", () => {
    const roots = [...css.matchAll(/^\.(ap-[a-z0-9-]+)\{/gm)].map((m) => m[1]);
    const twice = roots.filter((name, i) => roots.indexOf(name) !== i);
    expect(twice).toEqual([]);
  });

  it("keeps the film strip apart from the palette strip", () => {
    expect(css).toMatch(/^\.ap-film\{[^}]*overflow-x:auto/m);
    expect(css).not.toMatch(/^\.ap-strip\{[^}]*overflow-x:auto/m);
  });

  it("leaves room around the film strip's tiles, so its scrolling cuts neither the chosen edge nor the focus ring", () => {
    expect(css).toMatch(/^\.ap-film\{[^}]*;padding:var\(--space-1, 4px\)/m);
  });
});
