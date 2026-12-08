import { act, fireEvent, render, screen } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Toast, TOAST_ACTION_MS, TOAST_LONG_MS, TOAST_MS } from "./Toast";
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

  it("draws its actions alike, reading neither variant nor icon", () => {
    const undo = vi.fn<() => void>();
    const { container } = render(
      <Toast actions={[{ label: "Undo", onClick: undo, variant: "primary", icon: "rotate-left" }]}>
        Moved 3 files
      </Toast>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Undo" }));
    expect(undo).toHaveBeenCalledOnce();
    expect(container.querySelector(".ap-toast__action")?.className).toBe("ap-toast__action");
    expect(container.querySelector(".ap-icon")).toBeNull();
  });

  it("draws an action's keys after its label, with its tooltip, keeping the label its name", () => {
    const { container } = render(
      <Toast
        actions={[
          { label: "Undo", onClick: () => undefined, keys: ["Ctrl", "Z"], title: "Undo (Ctrl Z)" },
          { label: "Show", onClick: () => undefined },
        ]}
      >
        Moved 3 files
      </Toast>,
    );
    const undo = screen.getByRole("button", { name: "Undo" });
    expect(undo.title).toBe("Undo (Ctrl Z)");
    expect([...undo.querySelectorAll(".ap-toast__key")].map((k) => k.textContent)).toEqual(["Ctrl", "Z"]);
    expect(screen.getByRole("button", { name: "Show" }).querySelector(".ap-toast__key")).toBeNull();
    expect(container.querySelectorAll(".ap-toast__key")).toHaveLength(2);
  });

  it("draws no close button without onClose", () => {
    render(<Toast closeLabel="Close">Moved 3 files</Toast>);
    expect(screen.queryByRole("button", { name: "Close" })).toBeNull();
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
    // The host says each toast once: a toast is no live region of its own inside it.
    expect(container.querySelector(".ap-toast")?.getAttribute("aria-live")).toBe("off");
    expect([...container.querySelectorAll(".ap-toast")].map((e) => e.textContent)).toEqual(["Two", "Three", "Four"]);
  });

  it("draws in place for a board with inline", () => {
    const { container } = render(
      <ToastHost inline>
        <Toast>One</Toast>
      </ToastHost>,
    );
    expect(container.querySelector(".ap-toasts--inline")).not.toBeNull();
  });

  describe("the time a toast stays", () => {
    afterEach(() => {
      vi.useRealTimers();
    });

    it("stays 30 seconds when long", () => {
      vi.useFakeTimers();
      const left = vi.fn<() => void>();
      render(
        <Toast long actions={[{ label: "Undo", onClick: () => undefined }]} onTimeout={left}>
          Moved 400 files
        </Toast>,
      );
      act(() => {
        vi.advanceTimersByTime(TOAST_LONG_MS - 1);
      });
      expect(left).not.toHaveBeenCalled();
      act(() => {
        vi.advanceTimersByTime(1);
      });
      expect(left).toHaveBeenCalledOnce();
    });

    it("leaves after 6 seconds, or 10 with an action", () => {
      vi.useFakeTimers();
      const plain = vi.fn<() => void>();
      const acted = vi.fn<() => void>();
      render(
        <div>
          <Toast onTimeout={plain}>Copied</Toast>
          <Toast actions={[{ label: "Undo", onClick: () => undefined }]} onTimeout={acted}>
            Moved
          </Toast>
        </div>,
      );
      act(() => {
        vi.advanceTimersByTime(TOAST_MS - 1);
      });
      expect(plain).not.toHaveBeenCalled();
      act(() => {
        vi.advanceTimersByTime(1);
      });
      expect(plain).toHaveBeenCalledOnce();
      expect(acted).not.toHaveBeenCalled();
      act(() => {
        vi.advanceTimersByTime(TOAST_ACTION_MS - TOAST_MS);
      });
      expect(acted).toHaveBeenCalledOnce();
    });

    it("is held while the pointer is over it, and counts again after it leaves", () => {
      vi.useFakeTimers();
      const gone = vi.fn<() => void>();
      render(<Toast onTimeout={gone}>Copied</Toast>);
      const toast = screen.getByRole("status");
      act(() => {
        vi.advanceTimersByTime(TOAST_MS - 100);
      });
      fireEvent.mouseEnter(toast);
      act(() => {
        vi.advanceTimersByTime(TOAST_MS * 2);
      });
      expect(gone).not.toHaveBeenCalled();
      fireEvent.mouseLeave(toast);
      act(() => {
        vi.advanceTimersByTime(TOAST_MS);
      });
      expect(gone).toHaveBeenCalledOnce();
    });

    it("is held while the focus is in it, so an action reached by Tab stays", () => {
      vi.useFakeTimers();
      const gone = vi.fn<() => void>();
      render(
        <Toast onTimeout={gone} actions={[{ label: "Undo", onClick: () => undefined }]}>
          Moved 3 files
        </Toast>,
      );
      const undo = screen.getByRole("button", { name: "Undo" });
      act(() => undo.focus());
      act(() => {
        vi.advanceTimersByTime(TOAST_ACTION_MS * 2);
      });
      expect(gone).not.toHaveBeenCalled();
      act(() => undo.blur());
      act(() => {
        vi.advanceTimersByTime(TOAST_ACTION_MS);
      });
      expect(gone).toHaveBeenCalledOnce();
    });

    it("keeps counting when it is drawn again with a new onTimeout", () => {
      vi.useFakeTimers();
      const gone = vi.fn<() => void>();
      const { rerender } = render(<Toast onTimeout={() => gone()}>Copied</Toast>);
      act(() => {
        vi.advanceTimersByTime(TOAST_MS - 100);
      });
      rerender(<Toast onTimeout={() => gone()}>Copied</Toast>);
      act(() => {
        vi.advanceTimersByTime(100);
      });
      expect(gone).toHaveBeenCalledOnce();
    });

    it("keeps a failure until it is closed", () => {
      vi.useFakeTimers();
      const gone = vi.fn<() => void>();
      render(
        <Toast tone="danger" onTimeout={gone}>
          The export failed
        </Toast>,
      );
      act(() => {
        vi.advanceTimersByTime(TOAST_ACTION_MS * 10);
      });
      expect(gone).not.toHaveBeenCalled();
    });
  });
});
