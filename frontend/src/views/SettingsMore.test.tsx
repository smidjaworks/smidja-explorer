// The sections "Background work" and "Keyboard" of the settings, over a fake
// API: the switches of the background work are stored, each with the other
// as it is, and the key map is listed and searched.

import { fireEvent, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

describe("Settings, background work", () => {
  it("has both switches on until one is turned off, and stores each with the other", async () => {
    const { api } = await startedApp();
    await openSettingsAt("Background work");
    const fullScreen = await screen.findByRole("checkbox", { name: "Pause while a full-screen program is in front" });
    const battery = screen.getByRole("checkbox", { name: "Pause on battery" });
    expect([fullScreen, battery].map((box) => box instanceof HTMLInputElement && box.checked)).toEqual([true, true]);
    fireEvent.click(battery);
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(
        expect.objectContaining({ pauseFullScreen: true, pauseOnBattery: false }),
      ),
    );
    await vi.waitFor(() => expect(battery instanceof HTMLInputElement && battery.checked).toBe(false));
    fireEvent.click(fullScreen);
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(
        expect.objectContaining({ pauseFullScreen: false, pauseOnBattery: false }),
      ),
    );
  });
});

describe("Settings, keyboard", () => {
  it("lists the key map and finds a shortcut by its key", async () => {
    await startedApp();
    await openSettingsAt("Keyboard");
    expect(await screen.findByText("Type a path")).toBeTruthy();
    fireEvent.input(screen.getByRole("textbox", { name: "Find a shortcut" }), { target: { value: "ctrl e" } });
    expect(await screen.findByText("Show in Explorer")).toBeTruthy();
    expect(screen.queryByText("Type a path")).toBeNull();
    fireEvent.input(screen.getByRole("textbox", { name: "Find a shortcut" }), { target: { value: "nothing like it" } });
    expect(await screen.findByText("No shortcut matches.")).toBeTruthy();
  });
});
