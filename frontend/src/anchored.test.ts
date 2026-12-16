// A popover under its button: it opens only while the button is drawn.

import { expect, it, vi } from "vitest";
import { anchoredPopover } from "./anchored";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

it("opens under its button, and not while the button is not drawn", () => {
  const { popover, setAnchor, open } = anchoredPopover();
  open();
  expect(popover.value).toBeNull();
  setAnchor(document.createElement("button"));
  open();
  expect(popover.value).not.toBeNull();
  popover.value = null;
  setAnchor(null);
  open();
  expect(popover.value).toBeNull();
});
