import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { SidebarRow } from "./SidebarRow";

describe("SidebarRow", () => {
  it("colours its icon with a tint, and draws none without one", () => {
    const tinted = render(<SidebarRow label="Poses" icon="star" tint="warm" />);
    expect(screen.getByRole("button", { name: "Poses" }).className).toContain("ap-row--warm");
    tinted.unmount();
    render(<SidebarRow label="Poses" icon="star" />);
    expect(screen.getByRole("button", { name: "Poses" }).className).toBe("ap-row");
  });

  it("is the current place, muted, and calls onClick", () => {
    const onClick = vi.fn<() => void>();
    render(<SidebarRow label="Gone" icon="folder" note="Not found" muted current onClick={onClick} />);
    const row = screen.getByRole("button", { name: /Gone/ });
    expect(row.getAttribute("aria-current")).toBe("page");
    expect(row.className).toContain("is-muted");
    fireEvent.click(row);
    expect(onClick).toHaveBeenCalledOnce();
  });
});
