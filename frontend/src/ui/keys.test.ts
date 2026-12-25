import { describe, expect, it, vi } from "vitest";
import { asksMenu, clampStep, keepComposing, keepKeys, wrapping } from "./keys";

/** A keydown that tells whether it was stopped and its default prevented. */
function press(key: string): KeyboardEvent {
  return new KeyboardEvent("keydown", { key, cancelable: true, bubbles: true });
}

describe("keys", () => {
  it("takes the menu key and Shift+F10 as asking for a menu, F10 alone not", () => {
    expect(asksMenu(press("ContextMenu"))).toBe(true);
    expect(asksMenu(new KeyboardEvent("keydown", { key: "F10", shiftKey: true }))).toBe(true);
    expect(asksMenu(press("F10"))).toBe(false);
  });

  it("leaves a key to the input method while it composes, and lets it go no further", () => {
    const composed = new KeyboardEvent("keydown", { key: "Enter", isComposing: true });
    const stopped = vi.spyOn(composed, "stopPropagation");
    expect(keepComposing(composed)).toBe(true);
    expect(stopped).toHaveBeenCalledOnce();
    const own = press("Enter");
    const kept = vi.spyOn(own, "stopPropagation");
    expect(keepComposing(own)).toBe(false);
    expect(kept).not.toHaveBeenCalled();
  });

  it("holds a step at both ends", () => {
    expect(clampStep(0, -1, 5)).toBe(0);
    expect(clampStep(3, 1, 5)).toBe(4);
    expect(clampStep(4, 1, 5)).toBe(4);
    expect(clampStep(2, 6, 5)).toBe(4);
    expect(clampStep(2, -6, 5)).toBe(0);
  });

  it("wraps the arrows of the axis at both ends, Home and End to the first and the last", () => {
    const across = wrapping("horizontal");
    expect(across("ArrowRight", 2, 3)).toBe(0);
    expect(across("ArrowLeft", 0, 3)).toBe(2);
    expect(across("ArrowDown", 0, 3)).toBeUndefined();
    expect(across("End", 0, 3)).toBe(2);
    const down = wrapping("vertical");
    expect(down("ArrowDown", 1, 3)).toBe(2);
    expect(down("ArrowUp", 0, 3)).toBe(2);
    expect(down("Home", 2, 3)).toBe(0);
  });

  it("keeps every key inside, and closes on Escape when it can", () => {
    const close = vi.fn<() => void>();
    const other = press("Delete");
    const stop = vi.spyOn(other, "stopPropagation");
    expect(keepKeys(other, close)).toBe(false);
    expect(stop).toHaveBeenCalled();
    const escape = press("Escape");
    expect(keepKeys(escape, close)).toBe(true);
    expect(close).toHaveBeenCalledOnce();
    expect(escape.defaultPrevented).toBe(true);
  });

  it("lets Escape go on to whoever closes it when it cannot close itself", () => {
    const escape = press("Escape");
    const stop = vi.spyOn(escape, "stopPropagation");
    expect(keepKeys(escape, undefined)).toBe(false);
    expect(stop).not.toHaveBeenCalled();
    expect(escape.defaultPrevented).toBe(false);
  });
});
