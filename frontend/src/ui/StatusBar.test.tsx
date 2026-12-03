import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { StatusBar, type StatusBarItem } from "./StatusBar";

const items = (open: () => void): StatusBarItem[] => [
  { key: "light", tone: "ok", label: "Thumbnails", detail: "1,204 of 3,310", onOpen: open },
  {
    key: "worker",
    tone: "danger",
    icon: "alert",
    label: "Worker",
    detail: "not running",
    title: "Started again: 3 times",
    onOpen: open,
  },
  { key: "plain", tone: "idle", label: "Nothing to open" },
];

describe("StatusBar", () => {
  it("draws the counts, each segment with its words and its detail, and the version", () => {
    render(
      <StatusBar aria-label="Status bar" start={<span>412 files</span>} items={items(() => undefined)} end="0.9.4" />,
    );
    const bar = screen.getByRole("contentinfo", { name: "Status bar" });
    expect(bar.querySelector(".ap-statusbar__start")?.textContent).toBe("412 files");
    expect(screen.getByRole("button", { name: /Thumbnails/ }).textContent).toContain("1,204 of 3,310");
    expect(screen.getByRole("button", { name: /Worker/ }).getAttribute("title")).toBe("Started again: 3 times");
    expect(bar.querySelector(".ap-statusbar__end")?.textContent).toBe("0.9.4");
  });

  it("makes only a segment that opens something a button", () => {
    render(<StatusBar aria-label="Status bar" items={items(() => undefined)} />);
    expect(screen.getAllByRole("button")).toHaveLength(2);
    expect(screen.queryByRole("button", { name: /Nothing to open/ })).toBeNull();
  });

  it("opens a segment's place on a click; Enter and Space are a native button's, in the tab order", () => {
    const open = vi.fn();
    render(<StatusBar aria-label="Status bar" items={items(open)} />);
    const first = screen.getByRole("button", { name: /Thumbnails/ });
    fireEvent.click(first);
    expect(open).toHaveBeenCalledTimes(1);
    expect(first.tagName).toBe("BUTTON");
    expect(first.getAttribute("type")).toBe("button");
    expect(first.tabIndex).toBe(0);
    first.focus();
    expect(document.activeElement).toBe(first);
    expect(first.classList.contains("ap-statusbar__seg")).toBe(true);
  });
});
