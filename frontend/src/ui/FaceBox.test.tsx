import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { FaceBox } from "./FaceBox";

describe("FaceBox", () => {
  it("is hidden from a screen reader when nothing names it", () => {
    const { container } = render(<FaceBox x={0.1} y={0.1} width={0.2} height={0.2} look="none" />);
    expect(screen.queryByRole("img")).toBeNull();
    expect(container.querySelector(".ap-facebox")?.getAttribute("aria-hidden")).toBe("true");
  });

  it("is placed by fractions of the picture, as percentages of its box", () => {
    render(<FaceBox x={0.22} y={0.18} width={0.13} height={0.07} aria-label="A face, no one named" />);
    const box = screen.getByRole("img", { name: "A face, no one named" });
    expect(box.style.left).toBe("22%");
    expect(box.style.top).toBe("18%");
    expect(box.style.width).toBe("13%");
    expect(box.style.height).toBe("7%");
    expect(box.classList.contains("ap-facebox--none")).toBe(true);
    expect(box.querySelector(".ap-facebox__label")).toBeNull();
  });

  it("is a button when it can be pressed, named by its label", () => {
    const pressed = vi.fn<() => void>();
    render(<FaceBox x={0.1} y={0.1} width={0.2} height={0.3} look="yours" label="Mira Hoshi" onClick={pressed} />);
    const box = screen.getByRole("button", { name: "Mira Hoshi" });
    expect(box.classList.contains("ap-facebox--yours")).toBe(true);
    expect(box.querySelector(".ap-facebox__label")?.textContent).toBe("Mira Hoshi");
    fireEvent.click(box);
    expect(pressed).toHaveBeenCalledTimes(1);
  });

  it("shows a suggestion's name with its score, and takes another name for assistive technology", () => {
    render(
      <FaceBox
        x={0.47}
        y={0.24}
        width={0.11}
        height={0.22}
        look="suggested"
        label="Kei Arima? 84%"
        aria-label="Kei Arima, suggested"
        onClick={() => undefined}
      />,
    );
    const box = screen.getByRole("button", { name: "Kei Arima, suggested" });
    expect(box.classList.contains("ap-facebox--suggested")).toBe(true);
    expect(box.textContent).toBe("Kei Arima? 84%");
  });

  it("is a picture's mark, not a button, without a press", () => {
    render(<FaceBox x={0} y={0} width={0.5} height={0.5} look="yours" label="Mira Hoshi" />);
    expect(screen.queryByRole("button")).toBeNull();
    expect(screen.getByRole("img", { name: "Mira Hoshi" }).tagName).toBe("DIV");
  });

  it("is never a button when the face could not be read", () => {
    const pressed = vi.fn<() => void>();
    render(
      <FaceBox x={0} y={0} width={0.1} height={0.1} look="unread" aria-label="A face too small" onClick={pressed} />,
    );
    expect(screen.queryByRole("button")).toBeNull();
    const box = screen.getByRole("img", { name: "A face too small" });
    expect(box.classList.contains("ap-facebox--unread")).toBe(true);
    fireEvent.click(box);
    expect(pressed).not.toHaveBeenCalled();
  });

  it("writes no words for a face no one is named for or that could not be read", () => {
    const { container } = render(
      <>
        <FaceBox x={0} y={0} width={0.1} height={0.1} look="none" label="Mira Hoshi" />
        <FaceBox x={0.5} y={0} width={0.1} height={0.1} look="unread" label="Mira Hoshi" />
      </>,
    );
    expect(container.querySelector(".ap-facebox__label")).toBeNull();
  });

  it("is drawn strong when active", () => {
    const { rerender } = render(<FaceBox x={0} y={0} width={0.1} height={0.1} aria-label="A face" />);
    expect(screen.getByRole("img").classList.contains("is-active")).toBe(false);
    rerender(<FaceBox x={0} y={0} width={0.1} height={0.1} aria-label="A face" active />);
    expect(screen.getByRole("img").classList.contains("is-active")).toBe(true);
  });

  it("is a slider the owner places when it can be moved, its place read out", () => {
    const keyed = vi.fn<(event: KeyboardEvent) => void>();
    const move = {
      value: 40,
      valueText: "30% from the left",
      onPointerDown: vi.fn(),
      onPointerMove: vi.fn(),
      onPointerUp: vi.fn(),
      onWheel: vi.fn(),
      onKeyDown: keyed,
    };
    render(<FaceBox x={0.3} y={0} width={0.2} height={0.2} active move={move} aria-label="The square" />);
    const box = screen.getByRole("slider", { name: "The square" });
    expect(box.getAttribute("aria-valuetext")).toBe("30% from the left");
    expect(box.tabIndex).toBe(0);
    fireEvent.keyDown(box, { key: "ArrowLeft" });
    expect(keyed).toHaveBeenCalledOnce();
  });
});
