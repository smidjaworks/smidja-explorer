// "Show more": the next page while some are left, at most a page.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { ShowMore } from "./ShowMore";

const label = (count: number): string => `Show ${count} more`;

describe("ShowMore", () => {
  it("offers a page, or what is left when that is less", () => {
    const { rerender } = render(<ShowMore left={45} page={20} label={label} onMore={() => undefined} />);
    expect(screen.getByRole("button", { name: "Show 20 more" })).toBeTruthy();
    rerender(<ShowMore left={7} page={20} label={label} onMore={() => undefined} />);
    expect(screen.getByRole("button", { name: "Show 7 more" })).toBeTruthy();
  });

  it("asks for more on a press", () => {
    const onMore = vi.fn<() => void>();
    render(<ShowMore left={3} page={20} label={label} onMore={onMore} />);
    fireEvent.click(screen.getByRole("button"));
    expect(onMore).toHaveBeenCalledOnce();
  });

  it("draws nothing once all are shown", () => {
    const { container } = render(<ShowMore left={0} page={20} label={label} onMore={() => undefined} />);
    expect(container.innerHTML).toBe("");
  });
});
