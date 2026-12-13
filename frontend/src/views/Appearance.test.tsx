// The section "Appearance" of the settings, over a fake API: the theme is
// stored and shown at once, and so is the grids' spacing (board 154).

import { fireEvent, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

describe("Settings, appearance", () => {
  it("stores the theme and puts it on the window", async () => {
    const { api } = await startedApp();
    await openSettingsAt("Appearance");
    fireEvent.click(await screen.findByRole("radio", { name: "Graphite" }));
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ theme: "graphite" })),
    );
    expect(document.documentElement.getAttribute("data-theme")).toBe("graphite");
    fireEvent.click(screen.getByRole("radio", { name: "Same as Windows" }));
    await vi.waitFor(() => expect(document.documentElement.hasAttribute("data-theme")).toBe(false));
  });

  it("stores the grids' spacing, Comfortable until changed, and lays the grids out with it", async () => {
    const { api } = await startedApp();
    const spacing = await import("../gridspacing");
    await openSettingsAt("Appearance");
    const group = await screen.findByRole("radiogroup", { name: "Spacing in the grids" });
    expect(group.querySelector("[aria-checked='true']")?.textContent).toBe("Comfortable");
    expect(screen.getByText(/Only the grids of pictures change/)).toBeTruthy();
    fireEvent.click(screen.getByRole("radio", { name: "Compact" }));
    await vi.waitFor(() => expect(api.saveGridSpacing).toHaveBeenLastCalledWith("compact"));
    expect(spacing.underName()).toBe(4);
    expect(spacing.gridGap()).toBe(4);
    expect(spacing.nameAlone()).toBe(true);
    expect(document.documentElement.getAttribute("data-spacing")).toBe("compact");
  });
});
