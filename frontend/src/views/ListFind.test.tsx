// The find over a list (board 50): a filter's chip and its cross, a
// filter's picker and its menu, Ctrl K to the field, and the empty state
// with "Clear the find".

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi, type Mock } from "vitest";
import { ListFind, NoMatch, type FindFilter } from "./ListFind";

/** A Kind filter with its value and a spy for its changes. */
function kindFilter(value: string): FindFilter & { onChange: Mock<(value: string) => void> } {
  return {
    label: "Kind",
    value,
    options: [
      { value: "", label: "Any kind" },
      { value: "character", label: "Character" },
    ],
    onChange: vi.fn<(value: string) => void>(),
  };
}

describe("the find over a list", () => {
  it("shows a filter that is on as a chip whose cross takes it off, and none while it is off", () => {
    const on = kindFilter("character");
    const { unmount } = render(<ListFind label="Find a tag" text="" onText={vi.fn()} filters={[on]} />);
    fireEvent.click(screen.getByRole("button", { name: "Take Character off" }));
    expect(on.onChange).toHaveBeenCalledWith("");
    unmount();
    render(<ListFind label="Find a tag" text="" onText={vi.fn()} filters={[kindFilter("")]} />);
    expect(screen.queryByRole("button", { name: /Take .* off/ })).toBeNull();
  });

  it("chooses a filter's value from its picker's menu", async () => {
    const f = kindFilter("");
    render(<ListFind label="Find a tag" text="" onText={vi.fn()} filters={[f]} />);
    fireEvent.click(screen.getByRole("button", { name: /Kind/ }));
    const menu = await screen.findByRole("menu", { name: "Kind" });
    fireEvent.click(within(menu).getByText("Character"));
    expect(f.onChange).toHaveBeenCalledWith("character");
  });

  it("takes the text typed, and Ctrl K puts the focus in the field", () => {
    const onText = vi.fn();
    render(<ListFind label="Find a tag" text="" onText={onText} filters={[]} />);
    const field = screen.getByRole("textbox", { name: "Find a tag" });
    fireEvent.input(field, { target: { value: "rin" } });
    expect(onText).toHaveBeenCalledWith("rin");
    fireEvent.keyDown(window, { key: "k", ctrlKey: true });
    expect(document.activeElement).toBe(field);
  });

  it("says nothing matches, and Clear the find empties the field", () => {
    const clear = vi.fn();
    render(
      <NoMatch title='No tag matches "xyz"' onClear={clear}>
        The find looks at names.
      </NoMatch>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Clear the find" }));
    expect(clear).toHaveBeenCalled();
  });
});
