import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { LoadFailed } from "./LoadFailed";

describe("LoadFailed", () => {
  it("is a danger alert with what could not be loaded, why, and Try again", () => {
    const again = vi.fn<() => void>();
    const { container } = render(
      <LoadFailed title="The licences could not be loaded." action="Try again" onAction={again}>
        The data folder cannot be read.
      </LoadFailed>,
    );
    const alert = screen.getByRole("alert");
    expect(container.querySelector(".ap-banner--danger")).toBe(alert);
    expect(alert.querySelector("strong")?.textContent).toBe("The licences could not be loaded. ");
    expect(alert.textContent).toContain("The data folder cannot be read.");
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(again).toHaveBeenCalledOnce();
  });

  it("has no button where trying again cannot help", () => {
    render(<LoadFailed title="This file could not be opened.">The format is not known.</LoadFailed>);
    expect(screen.queryByRole("button")).toBeNull();
  });
});
