import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { FaceCutout } from "./FaceCutout";

describe("FaceCutout", () => {
  it("places the picture in a frame of its size so the face fills it", () => {
    render(
      <FaceCutout
        src="/thumb/7?s=l"
        size={72}
        place={{ width: 360, height: 180, left: -144.5, top: -54 }}
        aria-label="The matched face"
      />,
    );
    const frame = screen.getByRole("img", { name: "The matched face" });
    expect(frame.style.width).toBe("72px");
    expect(frame.style.height).toBe("72px");
    const img = frame.querySelector("img");
    expect(img?.getAttribute("src")).toBe("/thumb/7?s=l");
    expect(img?.style.width).toBe("360px");
    expect(img?.style.left).toBe("-144.5px");
    expect(img?.style.top).toBe("-54px");
    expect(img?.classList.contains("ap-cutout__cover")).toBe(false);
  });

  it("covers the frame without a place, 40 px and square unless told", () => {
    const { container } = render(<FaceCutout src="face.jpg" />);
    const frame = container.querySelector(".ap-cutout");
    expect(frame?.getAttribute("aria-hidden")).toBe("true");
    expect(frame?.classList.contains("ap-cutout--round")).toBe(false);
    expect(container.querySelector("img")?.classList.contains("ap-cutout__cover")).toBe(true);
    expect(container.querySelector<HTMLElement>(".ap-cutout")?.style.width).toBe("40px");
  });

  it("is round in place of an icon, and a flat colour in a mock-up", () => {
    const { container } = render(<FaceCutout shape="round" size={20} tone="#b9a48a" />);
    const frame = container.querySelector<HTMLElement>(".ap-cutout");
    expect(frame?.classList.contains("ap-cutout--round")).toBe(true);
    expect(frame?.style.background).toBe("#b9a48a");
    expect(frame?.querySelector("img")).toBeNull();
  });

  it("is dashed and empty while its picture waits for an answer", () => {
    const { container } = render(<FaceCutout waiting src="face.jpg" aria-label="A picture with several faces" />);
    const frame = container.querySelector(".ap-cutout");
    expect(frame?.classList.contains("ap-cutout--waiting")).toBe(true);
    expect(frame?.querySelector("img")).toBeNull();
  });

  it("is a button when it can be pressed", () => {
    const pressed = vi.fn<() => void>();
    render(<FaceCutout src="face.jpg" aria-label="A face used, 1 of 9" onClick={pressed} />);
    fireEvent.click(screen.getByRole("button", { name: "A face used, 1 of 9" }));
    expect(pressed).toHaveBeenCalledTimes(1);
  });

  it("is ticked in a grid of faces, pressed and edged", () => {
    const picked = vi.fn<(e: MouseEvent) => void>();
    render(<FaceCutout size={96} selected aria-label="A face, 2 of 12" onClick={picked} />);
    const face = screen.getByRole("button", { name: "A face, 2 of 12" });
    expect(face.getAttribute("aria-pressed")).toBe("true");
    expect(face.classList.contains("is-selected")).toBe(true);
    fireEvent.click(face, { ctrlKey: true });
    expect(picked.mock.calls[0]?.[0].ctrlKey).toBe(true);
  });

  it("is no toggle where faces are not selected", () => {
    render(<FaceCutout aria-label="A face used" onClick={() => undefined} />);
    expect(screen.getByRole("button", { name: "A face used" }).hasAttribute("aria-pressed")).toBe(false);
  });
});
