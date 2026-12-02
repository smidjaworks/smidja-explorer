import { describe, expect, it } from "vitest";
import { menuState } from "./menus";

describe("menuState", () => {
  it("starts closed", () => {
    expect(menuState<{ id: number }>().menu.value).toBeNull();
  });

  it("opens on a thing at a point, in place of the one open, and closes", () => {
    const m = menuState<{ id: number }>();
    m.open({ id: 3 }, { x: 1, y: 2 });
    expect(m.menu.value).toEqual({ id: 3, at: { x: 1, y: 2 } });
    m.open({ id: 4 }, { x: 5, y: 6 });
    expect(m.menu.value).toEqual({ id: 4, at: { x: 5, y: 6 } });
    m.close();
    expect(m.menu.value).toBeNull();
  });

  it("keeps each menu its own", () => {
    const a = menuState<{ id: number }>();
    const b = menuState<{ id: number }>();
    a.open({ id: 1 }, { x: 0, y: 0 });
    expect(b.menu.value).toBeNull();
  });
});
