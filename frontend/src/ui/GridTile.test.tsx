import { fireEvent, render } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { GridTile } from "./GridTile";

describe("GridTile", () => {
  it("draws the picture and says when it did not load", () => {
    const failed = vi.fn<() => void>();
    const { container } = render(<GridTile src="/thumb/1" onPictureError={failed} />);
    const img = container.querySelector("img");
    expect(img?.getAttribute("src")).toBe("/thumb/1");
    if (img) fireEvent.error(img);
    expect(failed).toHaveBeenCalledTimes(1);
  });

  it("draws the type in place of a picture for a file that has none", () => {
    const { container } = render(<GridTile kind="PDF" src="/thumb/1" />);
    expect(container.querySelector("img")).toBeNull();
    expect(container.textContent).toBe("PDF");
  });
});
