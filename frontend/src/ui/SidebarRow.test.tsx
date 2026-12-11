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

  it("puts its detail on a second line under the label", () => {
    const one = render(<SidebarRow label="smidja marketplace" icon="cloud" />);
    expect(screen.getByRole("button").querySelector(".ap-row__detail")).toBeNull();
    one.unmount();
    render(<SidebarRow label="smidja marketplace" icon="cloud" detail="Not open yet" />);
    const row = screen.getByRole("button", { name: /smidja marketplace/ });
    expect(row.className).toContain("ap-row--two");
    expect(row.querySelector(".ap-row__text .ap-row__detail")?.textContent).toBe("Not open yet");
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

  it("is a toggle with pressed: aria-pressed, never the current page, drawn as current while on", () => {
    const off = render(<SidebarRow label="dusk" icon="tag" pressed={false} />);
    const row = screen.getByRole("button", { name: "dusk" });
    expect(row.getAttribute("aria-pressed")).toBe("false");
    expect(row.className).not.toContain("is-current");
    off.unmount();
    render(<SidebarRow label="dusk" icon="tag" pressed />);
    const on = screen.getByRole("button", { name: "dusk" });
    expect(on.getAttribute("aria-pressed")).toBe("true");
    expect(on.hasAttribute("aria-current")).toBe(false);
    expect(on.className).toContain("is-current");
  });

  it("is an item of a tree with press.tree: its level, unfolded, selected while current, one tab stop", () => {
    const tree = { level: 2, expanded: false, tabStop: true };
    const first = render(<SidebarRow label="Art" current press={{ class: "", tree }} />);
    const row = screen.getByRole("treeitem", { name: "Art" });
    expect(row.getAttribute("aria-level")).toBe("2");
    expect(row.getAttribute("aria-expanded")).toBe("false");
    expect(row.getAttribute("aria-selected")).toBe("true");
    expect(row.tabIndex).toBe(0);
    first.unmount();
    render(<SidebarRow label="Empty" press={{ class: "", tree: { level: 1, expanded: undefined, tabStop: false } }} />);
    const leaf = screen.getByRole("treeitem", { name: "Empty" });
    expect(leaf.hasAttribute("aria-expanded")).toBe(false);
    expect(leaf.getAttribute("aria-selected")).toBe("false");
    expect(leaf.tabIndex).toBe(-1);
  });

  it("is no toggle without pressed", () => {
    render(<SidebarRow label="Pictures" icon="folder" />);
    expect(screen.getByRole("button", { name: "Pictures" }).hasAttribute("aria-pressed")).toBe(false);
  });
});
