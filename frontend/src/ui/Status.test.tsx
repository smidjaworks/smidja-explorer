import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { Status } from "./Status";

describe("Status", () => {
  it("is a dot in its tone and a word", () => {
    const { container } = render(<Status tone="warn">Paused</Status>);
    expect(container.querySelector(".ap-status--warn")?.textContent).toBe("Paused");
    expect(container.querySelector(".ap-status i")).not.toBeNull();
  });

  it("puts an icon in the dot's place, a detail after the word and one small button", () => {
    const onAction = vi.fn<() => void>();
    const { container } = render(
      <Status tone="danger" icon="lock" detail="since 14:02" action="Resume" onAction={onAction}>
        Failed
      </Status>,
    );
    expect(container.querySelector(".ap-status i")).toBeNull();
    expect(container.querySelector(".ap-status--icon svg")).not.toBeNull();
    expect(container.querySelector(".ap-status__detail")?.textContent).toBe("since 14:02");
    fireEvent.click(screen.getByRole("button", { name: "Resume" }));
    expect(onAction).toHaveBeenCalledOnce();
  });

  it("as a pill, keeps its words as text without onOpen", () => {
    const { container } = render(
      <Status shape="pill" tone="ok">
        Thumbnails 3 of 9
      </Status>,
    );
    expect(container.querySelector(".ap-pill--ok")).not.toBeNull();
    expect(screen.getByRole("status")).toBeTruthy();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("as a pill, opens the details from its words, apart from its one button", () => {
    const onOpen = vi.fn<() => void>();
    const onAction = vi.fn<() => void>();
    render(
      <Status shape="pill" tone="ok" action="Pause" onAction={onAction} onOpen={onOpen}>
        Thumbnails 3 of 9
      </Status>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Thumbnails 3 of 9" }));
    expect(onOpen).toHaveBeenCalledTimes(1);
    expect(onAction).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Pause" }));
    expect(onAction).toHaveBeenCalledTimes(1);
  });

  it("breaks its words only where a word alone is wider than the space, even inside a box that breaks anywhere (a Facts value)", () => {
    // jsdom lays nothing out, so the rule is read from the stylesheet: with
    // overflow-wrap anywhere inherited from .ap-fact dd, "Running" shrank to
    // "Runni ng" in the Queue's facts (board 61).
    const css = Object.values(
      import.meta.glob<string>("./components.css", { query: "?raw", import: "default", eager: true }),
    ).join("");
    expect(css).toMatch(/\.ap-status\{[^}]*overflow-wrap:break-word[^}]*\}/);
    expect(css).toMatch(/\.ap-fact dd\{[^}]*overflow-wrap:anywhere/);
  });
});
