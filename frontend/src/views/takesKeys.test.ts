// The keys of a tool tab in one order (toolKeys): Escape first, then the
// guards, then the size of the tiles, then the tab's own keys.

import { afterEach, describe, expect, it, vi } from "vitest";
import { open as helpOpen } from "../keyhelp";
import * as tiles from "../tilesize";
import { toolKeys, unpickOrClose } from "./takesKeys";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** A key pressed on `target` (the page when none is given). */
function press(key: string, target?: HTMLElement, more: KeyboardEventInit = {}): KeyboardEvent {
  const event = new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true, ...more });
  (target ?? document.body).dispatchEvent(event);
  return event;
}

/** A field on the page holding `text`. */
function field(text: string): HTMLInputElement {
  const input = document.createElement("input");
  input.value = text;
  document.body.append(input);
  return input;
}

/** The tab's keys, heard on the page while the test runs. */
function listen(keys: (event: KeyboardEvent) => void): void {
  document.body.addEventListener("keydown", keys);
  stops.push(() => document.body.removeEventListener("keydown", keys));
}

const stops: (() => void)[] = [];

afterEach(() => {
  for (const stop of stops.splice(0)) stop();
  document.body.replaceChildren();
  helpOpen.value = false;
});

describe("toolKeys", () => {
  it("closes on Escape, in an empty field too, but not in a field with text", () => {
    const close = vi.fn();
    listen(toolKeys({ close }));
    press("Escape");
    press("Escape", field(""));
    expect(close).toHaveBeenCalledTimes(2);
    press("Escape", field("cat"));
    expect(close).toHaveBeenCalledTimes(2);
  });

  it("hands the tab its keys, but not those typed into a field or under a question", () => {
    const act = vi.fn();
    listen(toolKeys({ close: vi.fn(), act }));
    press("ArrowDown");
    expect(act).toHaveBeenCalledTimes(1);
    press("ArrowDown", field(""));
    helpOpen.value = true;
    press("ArrowDown");
    expect(act).toHaveBeenCalledTimes(1);
  });

  it("takes a key from a field when the tab says so", () => {
    const act = vi.fn();
    listen(toolKeys({ close: vi.fn(), act, inField: (event) => event.key === "k" && event.ctrlKey }));
    press("k", field(""), { ctrlKey: true });
    press("j", field(""), { ctrlKey: true });
    expect(act).toHaveBeenCalledTimes(1);
  });

  it("steps the size of the tiles with Ctrl+ on a grid, and only there", () => {
    const act = vi.fn();
    listen(toolKeys({ close: vi.fn(), act }));
    const before = tiles.size.value;
    press("=", undefined, { ctrlKey: true });
    expect(tiles.size.value).toBe(before);
    expect(act).toHaveBeenCalledTimes(1);
    stops.splice(0).forEach((stop) => stop());
    listen(toolKeys({ close: vi.fn(), act, tiles: true }));
    press("=", undefined, { ctrlKey: true });
    expect(tiles.size.value).not.toBe(before);
    expect(act).toHaveBeenCalledTimes(1);
  });
});

describe("Escape on a tab that picks several (ADR 0060)", () => {
  it("unpicks first, then goes back", () => {
    let picked = true;
    const close = vi.fn();
    const escape = unpickOrClose(() => {
      const was = picked;
      picked = false;
      return was;
    }, close);
    escape();
    expect(close).not.toHaveBeenCalled();
    escape();
    expect(close).toHaveBeenCalledTimes(1);
  });
});
