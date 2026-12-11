// A setting's row: its title labels the control, its hint describes it, and the control sits at the row's end.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { SettingRow } from "./SettingRow";
import { Switch } from "./Switch";

describe("SettingRow", () => {
  it("makes the title the switch's label and the hint its description", () => {
    const onChange = vi.fn<(checked: boolean) => void>();
    render(
      <SettingRow
        title="Extensions on"
        hint="Off stops them all."
        controlId="ext-all"
        control={<Switch checked={false} onChange={onChange} />}
      />,
    );
    const box = screen.getByRole("switch", { name: "Extensions on" });
    expect(box.id).toBe("ext-all");
    expect(box.getAttribute("aria-describedby")).toBe("ext-all-hint");
    expect(document.getElementById("ext-all-hint")?.textContent).toBe("Off stops them all.");
    fireEvent.click(screen.getByText("Extensions on"));
    expect(onChange).toHaveBeenCalledWith(true);
  });

  it("is raised by default, plain when asked, and mutes its title while disabled", () => {
    const { container, rerender } = render(<SettingRow title="Theme" />);
    expect(container.firstElementChild?.className).toBe("ap-setrow ap-setrow--raised");
    rerender(<SettingRow title="Theme" variant="plain" disabled />);
    expect(container.firstElementChild?.className).toBe("ap-setrow ap-setrow--plain is-disabled");
    expect(container.querySelector(".ap-setrow__control")).toBeNull();
  });

  it("holds what belongs to the setting under its hint, and leaves a control without controlId as it is", () => {
    const { container } = render(
      <SettingRow title="Reads" control={<button type="button">Pick</button>}>
        <span>12% now</span>
      </SettingRow>,
    );
    expect(container.querySelector(".ap-setrow__more")?.textContent).toBe("12% now");
    expect(screen.getByRole("button", { name: "Pick" }).id).toBe("");
    expect(container.querySelector("label")).toBeNull();
  });
});
