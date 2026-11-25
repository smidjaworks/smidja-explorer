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

  it("draws the system's icon above the type, and says when the icon did not load", () => {
    const failed = vi.fn<() => void>();
    const { container } = render(<GridTile kind="PSD" icon="/icon/psd?s=48" src="/thumb/1" onIconError={failed} />);
    const imgs = container.querySelectorAll("img");
    expect(imgs.length).toBe(1);
    expect(imgs[0]?.getAttribute("src")).toBe("/icon/psd?s=48");
    expect(imgs[0]?.classList.contains("ap-tile__icon")).toBe(true);
    expect(container.textContent).toBe("PSD");
    expect(container.querySelector(".ap-tile--kind")).not.toBeNull();
    if (imgs[0]) fireEvent.error(imgs[0]);
    expect(failed).toHaveBeenCalledTimes(1);
  });

  it("is a flat tile of its kind with an icon alone", () => {
    const { container } = render(<GridTile icon="/icon/zip?s=16" height={28} tone="#123456" />);
    expect(container.querySelector(".ap-tile--kind")).not.toBeNull();
    expect(container.querySelector<HTMLElement>(".ap-tile__img")?.style.background).toBe("");
  });

  it("leaves the icon out of a tile that failed", () => {
    const { container } = render(<GridTile state="error" reason="Damaged" icon="/icon/psd?s=48" />);
    expect(container.querySelector("img")).toBeNull();
  });
});
