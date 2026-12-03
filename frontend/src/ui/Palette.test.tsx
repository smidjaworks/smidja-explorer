import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Palette } from "./Palette";

const COLOURS = [
  { hex: "#e9d8b4", share: 340, shareText: "34%", title: "#e9d8b4 · 34%. Search by it" },
  { hex: "#2f3b4a", share: 230, shareText: "23%", title: "#2f3b4a · 23%. Search by it" },
  { hex: "#b3402a", share: 90, shareText: "9%", title: "#b3402a · 9%. Search by it" },
];

describe("Palette", () => {
  it("at md shows the strip and each colour's code and share, in the strip's order", () => {
    const { container } = render(<Palette colors={COLOURS} aria-label="Palette of dusk.png" />);
    expect(container.querySelectorAll(".ap-strip__band")).toHaveLength(3);
    const codes = [...container.querySelectorAll(".ap-palette__code .ap-swatch__label")].map((el) => el.textContent);
    expect(codes).toEqual(["#e9d8b4", "#2f3b4a", "#b3402a"]);
    expect(container.querySelector(".ap-palette__code .ap-swatch__share")?.textContent).toBe("34%");
    expect(screen.getByRole("img", { name: "Palette of dusk.png" })).toBeTruthy();
  });

  it("at sm is the thin strip alone, the colour searched by marked", () => {
    const { container } = render(<Palette size="sm" colors={COLOURS} selected="#2f3b4a" />);
    expect(container.querySelector(".ap-strip--sm")).not.toBeNull();
    expect(container.querySelector(".ap-palette__codes")).toBeNull();
    expect(container.querySelectorAll(".ap-strip__band.is-selected")).toHaveLength(1);
  });

  it("searches by a colour from its band or its code, and hands on a code's menu and keys", () => {
    const pick = vi.fn<(hex: string) => void>();
    const menu = vi.fn<(hex: string, e: MouseEvent) => void>();
    const key = vi.fn<(hex: string, e: KeyboardEvent) => void>();
    render(<Palette colors={COLOURS} onPick={pick} onMenu={menu} onCodeKey={key} />);
    fireEvent.click(screen.getByRole("button", { name: "#2f3b4a · 23%. Search by it" }));
    const code = screen.getAllByRole("button").find((b) => b.textContent?.includes("#b3402a"));
    if (!code) throw new Error("no code for #b3402a");
    fireEvent.click(code);
    fireEvent.contextMenu(code);
    fireEvent.keyDown(code, { key: "c", ctrlKey: true });
    expect(pick.mock.calls).toEqual([["#2f3b4a"], ["#b3402a"]]);
    expect(menu.mock.calls[0]?.[0]).toBe("#b3402a");
    expect(key.mock.calls[0]?.[0]).toBe("#b3402a");
  });

  it("without colours is the dashed strip and, at md, why", () => {
    const { container } = render(<Palette colors={[]} empty="No colours to show." />);
    expect(container.querySelector(".ap-strip.is-none")).not.toBeNull();
    expect(container.querySelector(".ap-palette__empty")?.textContent).toBe("No colours to show.");
  });
});
