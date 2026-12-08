import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { SegmentedControl, segmentStep, type SegmentOption } from "./SegmentedControl";

type Sort = "name" | "size" | "added";
const SORTS: readonly SegmentOption<Sort>[] = [
  { value: "name", label: "name" },
  { value: "size", label: "size" },
  { value: "added", label: "added" },
];

function pressed(): (string | null)[] {
  return screen.getAllByRole("radio").map((b) => b.getAttribute("aria-checked"));
}

describe("SegmentedControl", () => {
  it("marks the chosen segment, and only it, as checked", () => {
    render(<SegmentedControl<Sort> options={SORTS} value="size" />);
    expect(pressed()).toEqual(["false", "true", "false"]);
  });

  it("starts on the first option without a value", () => {
    render(<SegmentedControl<Sort> options={SORTS} />);
    expect(pressed()).toEqual(["true", "false", "false"]);
  });

  it("calls onChange with the value of the clicked segment", () => {
    const onChange = vi.fn<(value: Sort) => void>();
    render(<SegmentedControl<Sort> options={SORTS} value="name" onChange={onChange} />);
    fireEvent.click(screen.getByRole("radio", { name: "added" }));
    expect(onChange.mock.calls).toEqual([["added"]]);
  });

  it("calls onChange on the segment that is already chosen too", () => {
    const onChange = vi.fn<(value: Sort) => void>();
    render(<SegmentedControl<Sort> options={SORTS} value="name" onChange={onChange} />);
    fireEvent.click(screen.getByRole("radio", { name: "name" }));
    expect(onChange.mock.calls).toEqual([["name"]]);
  });

  it("keeps its own choice when no value is given", () => {
    render(<SegmentedControl<Sort> options={SORTS} />);
    fireEvent.click(screen.getByRole("radio", { name: "size" }));
    expect(pressed()).toEqual(["false", "true", "false"]);
  });

  it("stays on the given value until the parent changes it", () => {
    const view = render(<SegmentedControl<Sort> options={SORTS} value="name" />);
    fireEvent.click(screen.getByRole("radio", { name: "size" }));
    expect(pressed()).toEqual(["true", "false", "false"]);
    view.rerender(<SegmentedControl<Sort> options={SORTS} value="size" />);
    expect(pressed()).toEqual(["false", "true", "false"]);
  });

  it("shows the label of an option and reports its value", () => {
    const onChange = vi.fn<(value: Sort) => void>();
    const options: readonly SegmentOption<Sort>[] = [
      { value: "name", label: "By name" },
      { value: "size", label: "By size" },
    ];
    render(<SegmentedControl<Sort> options={options} onChange={onChange} aria-label="Sort" />);
    fireEvent.click(screen.getByRole("radio", { name: "By size" }));
    expect(onChange.mock.calls).toEqual([["size"]]);
    expect(screen.getByRole("radiogroup", { name: "Sort" })).toBeTruthy();
  });

  it("greys a disabled choice, with why in its tooltip, and does not choose it", () => {
    const onChange = vi.fn<(value: Sort) => void>();
    const options = SORTS.map((o) => (o.value === "added" ? { ...o, disabled: true, title: "Not now" } : o));
    render(<SegmentedControl<Sort> options={options} value="name" onChange={onChange} />);
    const added = screen.getByRole("radio", { name: "added" });
    expect(added.hasAttribute("disabled")).toBe(true);
    expect(added.getAttribute("title")).toBe("Not now");
    fireEvent.click(added);
    expect(onChange).not.toHaveBeenCalled();
  });

  it("is one Tab stop, the chosen choice", () => {
    render(<SegmentedControl<Sort> options={SORTS} value="size" />);
    expect(screen.getAllByRole("radio").map((b) => b.tabIndex)).toEqual([-1, 0, -1]);
  });

  it("moves and chooses with the arrows, past a disabled choice, and gives the focus along", () => {
    const onChange = vi.fn<(value: Sort) => void>();
    const options = SORTS.map((o) => (o.value === "size" ? { ...o, disabled: true } : o));
    render(<SegmentedControl<Sort> options={options} onChange={onChange} />);
    const name = screen.getByRole("radio", { name: "name" });
    name.focus();
    fireEvent.keyDown(name, { key: "ArrowRight" });
    expect(onChange.mock.calls).toEqual([["added"]]);
    expect(document.activeElement).toBe(screen.getByRole("radio", { name: "added" }));
    fireEvent.keyDown(document.activeElement ?? name, { key: "ArrowRight" });
    expect(onChange.mock.calls.at(-1)).toEqual(["name"]);
  });

  it("steps to the ends with Home and End and ignores other keys", () => {
    expect(segmentStep("Home", 2, [false, true, true])).toBe(1);
    expect(segmentStep("End", 0, [true, true, false])).toBe(1);
    expect(segmentStep("ArrowLeft", 0, [true, true, true])).toBe(2);
    expect(segmentStep("a", 0, [true, true])).toBe(-1);
  });
});
