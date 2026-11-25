// The section "Appearance" of the settings, over a fake API: the theme is
// stored and shown at once.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

describe("Settings, appearance", () => {
  it("stores the theme and puts it on the window", async () => {
    const { api } = await startedApp();
    const set = await import("../settings");
    const { Settings } = await import("./Settings");
    set.show();
    render(<Settings />);
    fireEvent.click(await screen.findByRole("button", { name: "Appearance" }));
    fireEvent.click(await screen.findByRole("button", { name: "Graphite" }));
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ theme: "graphite" })),
    );
    expect(document.documentElement.getAttribute("data-theme")).toBe("graphite");
    fireEvent.click(screen.getByRole("button", { name: "Same as Windows" }));
    await vi.waitFor(() => expect(document.documentElement.hasAttribute("data-theme")).toBe(false));
  });
});
