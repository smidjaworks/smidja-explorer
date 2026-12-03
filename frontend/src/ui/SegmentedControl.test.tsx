import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { SegmentedControl, type SegmentOption } from "./SegmentedControl";

type Sort = "name" | "size" | "added";
const SORTS: readonly SegmentOption<Sort>[] = [
  { value: "name", label: "name" },
  { value: "size", label: "size" },
  { value: "added", label: "added" },
];

function pressed(): (string | null)[] {
  return screen.getAllByRole("button").map((b) => b.getAttribute("aria-pressed"));
}

describe("SegmentedControl", () => {
  it("marks the chosen segment, and only it, as pressed", () => {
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
    fireEvent.click(screen.getByRole("button", { name: "added" }));
    expect(onChange.mock.calls).toEqual([["added"]]);
  });

  it("calls onChange on the segment that is already chosen too", () => {
    const onChange = vi.fn<(value: Sort) => void>();
    render(<SegmentedControl<Sort> options={SORTS} value="name" onChange={onChange} />);
    fireEvent.click(screen.getByRole("button", { name: "name" }));
    expect(onChange.mock.calls).toEqual([["name"]]);
  });

  it("keeps its own choice when no value is given", () => {
    render(<SegmentedControl<Sort> options={SORTS} />);
    fireEvent.click(screen.getByRole("button", { name: "size" }));
    expect(pressed()).toEqual(["false", "true", "false"]);
  });

  it("stays on the given value until the parent changes it", () => {
    const view = render(<SegmentedControl<Sort> options={SORTS} value="name" />);
    fireEvent.click(screen.getByRole("button", { name: "size" }));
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
    fireEvent.click(screen.getByRole("button", { name: "By size" }));
    expect(onChange.mock.calls).toEqual([["size"]]);
    expect(screen.getByRole("group", { name: "Sort" })).toBeTruthy();
  });

  it("greys a disabled choice, with why in its tooltip, and does not choose it", () => {
    const onChange = vi.fn<(value: Sort) => void>();
    const options = SORTS.map((o) => (o.value === "added" ? { ...o, disabled: true, title: "Not now" } : o));
    render(<SegmentedControl<Sort> options={options} value="name" onChange={onChange} />);
    const added = screen.getByRole("button", { name: "added" });
    expect(added.hasAttribute("disabled")).toBe(true);
    expect(added.getAttribute("title")).toBe("Not now");
    fireEvent.click(added);
    expect(onChange).not.toHaveBeenCalled();
  });
});
