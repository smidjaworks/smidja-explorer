import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "./Toast";
import { ToastHost } from "./ToastHost";

describe("Toast", () => {
  it("says what happened, with at most two actions", () => {
    const undo = vi.fn<() => void>();
    const show = vi.fn<() => void>();
    const third = vi.fn<() => void>();
    render(
      <Toast
        actions={[
          { label: "Undo", onClick: undo },
          { label: "Show", onClick: show },
          { label: "More", onClick: third },
        ]}
      >
        Moved 3 files
      </Toast>,
    );
    expect(screen.getByRole("status").textContent).toContain("Moved 3 files");
    fireEvent.click(screen.getByRole("button", { name: "Undo" }));
    fireEvent.click(screen.getByRole("button", { name: "Show" }));
    expect(undo).toHaveBeenCalledOnce();
    expect(show).toHaveBeenCalledOnce();
    expect(screen.queryByRole("button", { name: "More" })).toBeNull();
  });

  it("closes from its close button, drawn only when named", () => {
    const onClose = vi.fn<() => void>();
    const { rerender } = render(<Toast onClose={onClose}>Saved</Toast>);
    expect(screen.queryByRole("button")).toBeNull();
    rerender(
      <Toast onClose={onClose} closeLabel="Close">
        Saved
      </Toast>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(onClose).toHaveBeenCalledOnce();
  });

  it("is an alert with a danger bar when something failed", () => {
    const { container } = render(<Toast tone="danger">The export failed</Toast>);
    expect(screen.getByRole("alert").textContent).toContain("The export failed");
    expect(container.querySelector(".ap-toast--danger")).not.toBeNull();
  });
});

describe("ToastHost", () => {
  it("shows the last three toasts, oldest first, in a polite live region", () => {
    const { container } = render(
      <ToastHost>
        <Toast>One</Toast>
        {null}
        <Toast>Two</Toast>
        <Toast>Three</Toast>
        <Toast>Four</Toast>
      </ToastHost>,
    );
    const host = container.querySelector(".ap-toasts");
    expect(host?.getAttribute("aria-live")).toBe("polite");
    expect([...container.querySelectorAll(".ap-toast")].map((e) => e.textContent)).toEqual(["Two", "Three", "Four"]);
  });
});
