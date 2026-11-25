import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { IconName } from "./Icon";
import { IconPicker, iconStep, type IconTint, type TintOption } from "./IconPicker";

// Eight icons: a row of six and a row of two.
const ICONS: readonly IconName[] = ["folder", "star", "heart", "bookmark", "pin", "image", "images", "palette"];
const TINTS: readonly TintOption[] = [
  { value: "ink", label: "Ink" },
  { value: "cool", label: "Slate" },
  { value: "warm", label: "Clay" },
];
const label = (name: IconName): string => `Icon ${name}`;
const icon = (name: IconName): HTMLElement => screen.getByRole("button", { name: label(name) });

describe("IconPicker", () => {
  it("marks the chosen icon and colour as pressed, and only the chosen icon is reached by Tab", () => {
    render(<IconPicker icons={ICONS} value="star" onChange={() => {}} iconLabel={label} tints={TINTS} tint="cool" />);
    expect(icon("star").getAttribute("aria-pressed")).toBe("true");
    expect(icon("folder").getAttribute("aria-pressed")).toBe("false");
    expect(icon("star").tabIndex).toBe(0);
    expect(icon("folder").tabIndex).toBe(-1);
    expect(screen.getByRole("button", { name: "Slate" }).getAttribute("aria-pressed")).toBe("true");
  });

  it("calls onChange with the icon and onTint with the colour pressed", () => {
    const onChange = vi.fn<(name: IconName) => void>();
    const onTint = vi.fn<(tint: IconTint) => void>();
    render(
      <IconPicker icons={ICONS} value="star" onChange={onChange} iconLabel={label} tints={TINTS} onTint={onTint} />,
    );
    fireEvent.click(icon("heart"));
    fireEvent.click(screen.getByRole("button", { name: "Clay" }));
    expect(onChange.mock.calls).toEqual([["heart"]]);
    expect(onTint.mock.calls).toEqual([["warm"]]);
  });

  it("draws no row of colours without tints", () => {
    render(<IconPicker icons={ICONS} value="star" onChange={() => {}} iconLabel={label} />);
    expect(screen.queryByRole("button", { name: "Ink" })).toBeNull();
  });

  it("starts on the chosen icon, moves with the arrows by icon and by row, and closes on Escape", () => {
    const onClose = vi.fn<() => void>();
    render(<IconPicker autoFocus icons={ICONS} value="star" onChange={() => {}} iconLabel={label} onClose={onClose} />);
    expect(document.activeElement).toBe(icon("star"));
    fireEvent.keyDown(icon("star"), { key: "ArrowRight" });
    expect(document.activeElement).toBe(icon("heart"));
    fireEvent.keyDown(icon("heart"), { key: "ArrowDown" });
    expect(document.activeElement).toBe(icon("palette"));
    fireEvent.keyDown(icon("palette"), { key: "Home" });
    expect(document.activeElement).toBe(icon("folder"));
    fireEvent.keyDown(icon("folder"), { key: "Escape" });
    expect(onClose).toHaveBeenCalledOnce();
  });

  it("keeps its keys from the window", () => {
    const onWindowKey = vi.fn<() => void>();
    window.addEventListener("keydown", onWindowKey);
    render(<IconPicker icons={ICONS} value="star" onChange={() => {}} iconLabel={label} />);
    fireEvent.keyDown(icon("star"), { key: "Delete" });
    window.removeEventListener("keydown", onWindowKey);
    expect(onWindowKey).not.toHaveBeenCalled();
  });
});

describe("iconStep", () => {
  it("moves by one, by a row of six, and to the ends, held at the ends", () => {
    expect(iconStep("ArrowRight", 0, 24)).toBe(1);
    expect(iconStep("ArrowDown", 2, 24)).toBe(8);
    expect(iconStep("ArrowUp", 2, 24)).toBe(0);
    expect(iconStep("ArrowDown", 20, 24)).toBe(23);
    expect(iconStep("ArrowLeft", 0, 24)).toBe(0);
    expect(iconStep("End", 3, 24)).toBe(23);
    expect(iconStep("Home", 3, 24)).toBe(0);
    expect(iconStep("a", 3, 24)).toBeUndefined();
  });
});
