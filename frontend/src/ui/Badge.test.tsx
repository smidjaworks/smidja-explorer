import { render } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { Badge } from "./Badge";

// jsdom lays nothing out, so the rules are read from the stylesheet.
const css = Object.values(
  import.meta.glob<string>("./components.css", { query: "?raw", import: "default", eager: true }),
).join("");

describe("Badge", () => {
  it("is a count unless it is said otherwise, and never marked by itself", () => {
    const { container } = render(<Badge>12</Badge>);
    expect(container.firstElementChild?.className).toBe("ap-badge ap-badge--count");
  });

  it("marks a key a search found", () => {
    const { container } = render(
      <Badge variant="key" marked>
        Ctrl
      </Badge>,
    );
    expect(container.firstElementChild?.className).toBe("ap-badge ap-badge--key is-marked");
  });

  it("rings a marked key in the accent, and leaves the mark inside it without its fill", () => {
    expect(css).toMatch(
      /^\.ap-badge--key\.is-marked\{box-shadow:0 0 0 var\(--stroke-strong, 2px\) var\(--accent, #151515\)\}$/m,
    );
    expect(css).toMatch(/^\.ap-badge--key \.ap-mark\{background:transparent;color:inherit\}$/m);
  });
});
