import { act, fireEvent, render, screen } from "@testing-library/preact";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Snippet } from "./Snippet";

describe("Snippet", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it("shows the text whole under its label, focusable, named by the label", () => {
    const text = 'claude mcp add reflib -- "C:\\Program Files\\reflib\\smidja.exe" mcp';
    render(
      <Snippet label="Claude Code" copyLabel="Copy" copiedLabel="Copied" onCopy={() => undefined}>
        {text}
      </Snippet>,
    );
    const pre = screen.getByLabelText("Claude Code");
    expect(pre.tagName).toBe("PRE");
    expect(pre.textContent).toBe(text);
    expect(pre.getAttribute("tabindex")).toBe("0");
  });

  it("copies on a press and says Copied for two seconds", () => {
    const onCopy = vi.fn();
    render(
      <Snippet aria-label="Settings" copyLabel="Copy" copiedLabel="Copied" onCopy={onCopy}>
        {"{}"}
      </Snippet>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Copy" }));
    expect(onCopy).toHaveBeenCalledOnce();
    expect(screen.getByRole("button").textContent).toContain("Copied");
    act(() => {
      vi.advanceTimersByTime(2000);
    });
    expect(screen.getByRole("button").textContent).toBe("Copy");
  });
});
