import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { GroupHeader } from "./GroupHeader";

describe("GroupHeader", () => {
  it("is a button as a whole with onClick, and hands on the event", () => {
    const onClick = vi.fn<(event: MouseEvent) => void>();
    render(<GroupHeader name="Today" count={38} note="Selected" onClick={onClick} />);
    const header = screen.getByRole("button", { name: /Today/ });
    expect(header.textContent).toContain("38");
    fireEvent.click(header, { ctrlKey: true });
    expect(onClick).toHaveBeenCalledOnce();
    expect(onClick.mock.calls[0]?.[0].ctrlKey).toBe(true);
  });

  it("is plain text without onClick, and sticks when asked", () => {
    const { container } = render(<GroupHeader name="Yesterday" count={0} sticky />);
    expect(screen.queryByRole("button")).toBeNull();
    expect(screen.getByText("0")).toBeTruthy();
    expect(container.querySelector(".ap-group--sticky")).not.toBeNull();
  });
});
