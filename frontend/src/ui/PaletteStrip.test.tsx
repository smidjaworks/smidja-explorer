import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { PaletteStrip } from "./PaletteStrip";

const colours = [
  { hex: "#e9d8b4", share: 340, title: "#e9d8b4 · 34%" },
  { hex: "#2f3b4a", share: 230, title: "#2f3b4a · 23%" },
];

describe("PaletteStrip", () => {
  it("draws each band as wide as its share, with its tooltip, as one picture", () => {
    const { container } = render(<PaletteStrip colors={colours} aria-label="Palette of a.png" />);
    const bands = container.querySelectorAll<HTMLElement>(".ap-strip__band");
    expect(bands).toHaveLength(2);
    expect(bands[0]?.style.flexGrow).toBe("340");
    expect(bands[1]?.title).toBe("#2f3b4a · 23%");
    expect(screen.getByRole("img", { name: "Palette of a.png" })).toBeTruthy();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("with no colour is the dashed bar", () => {
    const { container } = render(<PaletteStrip colors={[]} size="sm" />);
    expect(container.querySelector(".ap-strip.is-none.ap-strip--sm")).not.toBeNull();
  });

  it("with onPick makes each band a button named by its tooltip, the picked one marked", () => {
    const picked = vi.fn<(hex: string) => void>();
    const { container } = render(<PaletteStrip colors={colours} selected="#2f3b4a" onPick={picked} />);
    fireEvent.click(screen.getByRole("button", { name: "#e9d8b4 · 34%" }));
    expect(picked).toHaveBeenCalledWith("#e9d8b4");
    expect(container.querySelector(".is-selected")?.getAttribute("title")).toBe("#2f3b4a · 23%");
    expect(screen.getByRole("group")).toBeTruthy();
  });
});
