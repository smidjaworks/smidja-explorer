import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { FolderTile } from "./FolderTile";

describe("FolderTile", () => {
  it("is a button of its own only with onClick", () => {
    const onClick = vi.fn<() => void>();
    const view = render(<FolderTile name="Poses" onClick={onClick} />);
    fireEvent.click(screen.getByRole("button", { name: "Poses" }));
    expect(onClick).toHaveBeenCalledOnce();
    view.unmount();
    render(<FolderTile name="Poses" />);
    expect(screen.queryByRole("button")).toBeNull();
    expect(screen.getByText("Poses")).toBeTruthy();
  });
});
