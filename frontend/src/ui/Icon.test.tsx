import { render } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { Icon, isIconName, type IconName } from "./Icon";

// The design system's IconName, in its order (design/system/project/components/index.d.ts).
const NAMES: readonly IconName[] = [
  "search",
  "close",
  "folder",
  "check",
  "chevron-down",
  "chevron-right",
  "chevron-left",
  "arrow-left",
  "arrow-right",
  "arrow-up",
  "plus",
  "pause",
  "play",
  "lock",
  "tag",
  "image",
  "trash",
  "pin",
  "star",
  "heart",
  "heart-filled",
  "bookmark",
  "images",
  "palette",
  "brush",
  "pencil",
  "user",
  "users",
  "camera",
  "film",
  "book",
  "flag",
  "box",
  "home",
  "download",
  "cloud",
  "sparkle",
  "eye",
  "layers",
  "rotate-left",
  "rotate-right",
  "flip-horizontal",
  "flip-vertical",
  "zoom-in",
  "zoom-out",
  "full-screen",
  "exit-full-screen",
  "alert",
  "file",
  "find-similar",
  "mask",
  "target",
  "info",
  "minimise",
  "maximise",
  "restore",
  "dimensions",
  "help",
  "menu",
  "external",
  "extension",
  "shield",
  "key",
  "refresh",
  "more",
  "terminal",
];

describe("Icon", () => {
  it.each(NAMES)("draws %s on the 16px grid with at least one shape", (name) => {
    const { container } = render(<Icon name={name} />);
    const svg = container.querySelector("svg");
    expect(svg?.getAttribute("viewBox")).toBe("0 0 16 16");
    expect(svg?.children.length).toBeGreaterThan(0);
  });

  it("is hidden from screen readers without a label, and an image with one", () => {
    const plain = render(<Icon name="pin" />);
    expect(plain.container.querySelector("svg")?.getAttribute("aria-hidden")).toBe("true");
    plain.unmount();
    const named = render(<Icon name="rotate-right" label="Rotate right" />);
    const svg = named.container.querySelector("svg");
    expect(svg?.getAttribute("role")).toBe("img");
    expect(svg?.getAttribute("aria-label")).toBe("Rotate right");
  });

  it("fills only heart-filled, the same outline as the heart", () => {
    const outline = render(<Icon name="heart" />).container.querySelector("path");
    const filled = render(<Icon name="heart-filled" />).container.querySelector("path");
    expect(outline?.getAttribute("fill")).toBeNull();
    expect(filled?.getAttribute("fill")).toBe("currentColor");
    expect(filled?.getAttribute("d")).toBe(outline?.getAttribute("d"));
  });

  it("draws play as pause's other face: an outlined triangle pointing right, on the pause's height from its first bar", () => {
    const pause = render(<Icon name="pause" />).container.querySelector("path");
    const play = render(<Icon name="play" />).container.querySelector("path");
    expect(play?.getAttribute("fill")).toBeNull();
    expect(pause?.getAttribute("d")?.startsWith("M5.5 3.5v9")).toBe(true);
    expect(play?.getAttribute("d")).toBe("M5.5 3.5v9L12 8z");
  });

  it("knows its names, and no other", () => {
    expect(isIconName("extension")).toBe(true);
    expect(isIconName("toString")).toBe(false);
    expect(isIconName("not-an-icon")).toBe(false);
  });

  it("takes a size", () => {
    const { container } = render(<Icon name="star" size={24} />);
    expect(container.querySelector("svg")?.getAttribute("width")).toBe("24");
  });
});
