// Sorting by several keys in the toolbar's panel and in the details view's
// header, over a fake API.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

async function drawn() {
  const { api, s } = await startedApp();
  const { SortMore } = await import("./SortOrder");
  const { DetailsHead } = await import("./Details");
  render(
    <>
      <SortMore />
      <DetailsHead />
    </>,
  );
  return { api, s };
}

describe("the panel behind More", () => {
  it("adds a key, names the order on its button, and goes back to one key", async () => {
    const { api } = await drawn();
    const sorting = await import("../sorting");
    fireEvent.click(screen.getByRole("button", { name: "More" }));
    fireEvent.click(await screen.findByRole("button", { name: "Add a key" }));
    expect(sorting.order.value).toEqual([
      { key: "created", ascending: false },
      { key: "modified", ascending: false },
    ]);
    expect(api.setOrder).toHaveBeenLastCalledWith(4, sorting.order.value);
    expect(await screen.findByRole("button", { name: "Added ↓, then Changed ↓" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Back to one key" }));
    expect(sorting.order.value).toEqual([{ key: "created", ascending: false }]);
  });

  it("changes a key from its menu, and its direction, and offers the default once the folder has its own", async () => {
    await drawn();
    const sorting = await import("../sorting");
    fireEvent.click(screen.getByRole("button", { name: "More" }));
    expect(screen.queryByRole("button", { name: "Use the default order" })).toBeNull();
    fireEvent.click(await screen.findByRole("button", { name: /Added/ }));
    fireEvent.click(await screen.findByRole("menuitemradio", { name: "File type" }));
    expect(sorting.order.value).toEqual([{ key: "ext", ascending: true }]);
    fireEvent.click(await screen.findByRole("button", { name: "Z to A" }));
    expect(sorting.order.value).toEqual([{ key: "ext", ascending: false }]);
    fireEvent.click(await screen.findByRole("button", { name: "Use the default order" }));
    expect(sorting.order.value).toEqual([{ key: "created", ascending: false }]);
    expect(sorting.ownOrder.value).toBe(false);
  });

  it("is a Popover: Escape or its close button closes it, and the focus goes back to More", async () => {
    await drawn();
    const more = screen.getByRole("button", { name: "More" });
    more.focus();
    fireEvent.click(more);
    const popover = await screen.findByRole("dialog", { name: "Sort by" });
    fireEvent.keyDown(popover, { key: "Escape" });
    expect(screen.queryByRole("dialog", { name: "Sort by" })).toBeNull();
    expect(document.activeElement).toBe(more);
    fireEvent.click(more);
    fireEvent.click(await screen.findByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog", { name: "Sort by" })).toBeNull();
  });
});

describe("the details view's header", () => {
  it("sorts by a column alone, and with Shift adds it as the next key, showing places and arrows", async () => {
    await drawn();
    const sorting = await import("../sorting");
    fireEvent.click(screen.getByRole("button", { name: "Kind" }));
    expect(sorting.order.value).toEqual([{ key: "kind", ascending: true }]);
    fireEvent.click(await screen.findByRole("button", { name: "Changed" }), { shiftKey: true });
    expect(sorting.order.value).toEqual([
      { key: "kind", ascending: true },
      { key: "modified", ascending: false },
    ]);
    expect(await screen.findByRole("button", { name: "Kind 1 ↑" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Changed 2 ↓" })).toBeTruthy();
  });
});
