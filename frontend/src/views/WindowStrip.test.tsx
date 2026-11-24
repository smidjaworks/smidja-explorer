// The strip at the top of the window, over a fake API.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

async function drawn() {
  vi.resetModules();
  const api = vi.mocked(await import("../api"));
  controlsOf(api).reset();
  const s = await import("../state");
  const set = await import("../settings");
  const { WindowStrip } = await import("./WindowStrip");
  s.start();
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
  render(<WindowStrip />);
  return { api, set };
}

// The first test pays for importing the whole state; under the full parallel
// run that can pass the default 5 seconds.
describe("the strip at the top of the window", { timeout: 20_000 }, () => {
  it("names the open folder in its tab, and the settings while they are open", async () => {
    const { set } = await drawn();
    expect(screen.getByRole("tab", { name: "Pictures" })).toBeTruthy();
    set.show();
    expect(await screen.findByRole("tab", { name: "Settings" })).toBeTruthy();
  });

  it("has the window's three buttons, marked for the system", async () => {
    const { api } = await drawn();
    const min = screen.getByRole("button", { name: "Minimise" });
    const max = screen.getByRole("button", { name: "Maximise" });
    const close = screen.getByRole("button", { name: "Close" });
    expect(min.classList.contains("window-button--min")).toBe(true);
    expect(max.classList.contains("window-button--max")).toBe(true);
    expect(close.classList.contains("window-button--close")).toBe(true);
    fireEvent.click(min);
    fireEvent.click(max);
    fireEvent.click(close);
    expect(api.minimiseWindow).toHaveBeenCalledOnce();
    expect(api.toggleMaximiseWindow).toHaveBeenCalledOnce();
    expect(api.closeWindow).toHaveBeenCalledOnce();
  });
});
