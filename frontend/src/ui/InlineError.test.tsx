import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { InlineError } from "./InlineError";

describe("InlineError", () => {
  it("says a failure at once, the alert mark before the words", () => {
    render(<InlineError>The folder could not be read.</InlineError>);
    const alert = screen.getByRole("alert");
    expect(alert.className).toBe("ap-inline-error");
    expect(alert.querySelector(".ap-icon")).not.toBeNull();
    expect(alert.querySelector(".ap-inline-error__text")?.textContent).toBe("The folder could not be read.");
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("draws nothing without words", () => {
    const { container } = render(<InlineError>{""}</InlineError>);
    expect(container.innerHTML).toBe("");
  });

  it("offers one small plain button after the words", () => {
    const onAction = vi.fn();
    render(
      <InlineError action="Try again" onAction={onAction}>
        The licence could not be saved.
      </InlineError>,
    );
    const button = screen.getByRole("button", { name: "Try again" });
    expect(button.className).toContain("ap-btn--plain");
    expect(button.className).toContain("ap-btn--xs");
    fireEvent.click(button);
    expect(onAction).toHaveBeenCalledTimes(1);
  });
});
