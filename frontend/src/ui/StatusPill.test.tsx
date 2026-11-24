import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { StatusPill } from "./StatusPill";

describe("StatusPill", () => {
  it("keeps its words as text without onOpen", () => {
    render(<StatusPill tone="ok">Thumbnails 3 of 9</StatusPill>);
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("opens the details from its words, apart from its one button", () => {
    const onOpen = vi.fn();
    const onAction = vi.fn();
    render(
      <StatusPill tone="ok" action="Pause" onAction={onAction} onOpen={onOpen}>
        Thumbnails 3 of 9
      </StatusPill>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Thumbnails 3 of 9" }));
    expect(onOpen).toHaveBeenCalledTimes(1);
    expect(onAction).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Pause" }));
    expect(onAction).toHaveBeenCalledTimes(1);
  });
});
