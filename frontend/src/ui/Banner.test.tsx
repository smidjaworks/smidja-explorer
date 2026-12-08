import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Banner } from "./Banner";

describe("Banner", () => {
  it("calls onAction from its one button", () => {
    const onAction = vi.fn<() => void>();
    render(
      <Banner action="Add to library" onAction={onAction}>
        Not in the library.
      </Banner>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Add to library" }));
    expect(onAction).toHaveBeenCalledTimes(1);
  });

  it("puts itself away by a cross named by closeLabel", () => {
    const onClose = vi.fn<() => void>();
    render(
      <Banner action="Add to library" onClose={onClose} closeLabel="Hide for this folder">
        Not in the library.
      </Banner>,
    );
    const cross = screen.getByRole("button", { name: "Hide for this folder" });
    expect(cross.title).toBe("Hide for this folder");
    fireEvent.click(cross);
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("has no close while it waits for an answer", () => {
    render(
      <Banner tone="warn" onClose={() => undefined} closeLabel="Hide">
        Drive E: is not connected.
      </Banner>,
    );
    expect(screen.queryByRole("button", { name: "Hide" })).toBeNull();
  });
});
