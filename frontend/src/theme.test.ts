import { describe, expect, it } from "vitest";
import { applyTheme, asTheme } from "./theme";

describe("the theme", () => {
  it("reads a stored value, and follows the system for anything else", () => {
    expect(asTheme("graphite")).toBe("graphite");
    expect(asTheme("paper")).toBe("paper");
    expect(asTheme("dark")).toBe("system");
    expect(asTheme(undefined)).toBe("system");
  });

  it("names a chosen theme on the root and leaves the system's alone", () => {
    const root = document.createElement("html");
    applyTheme("graphite", root);
    expect(root.getAttribute("data-theme")).toBe("graphite");
    applyTheme("system", root);
    expect(root.hasAttribute("data-theme")).toBe(false);
  });
});
