// The sections "Background work", "Window and tray" and "Keyboard" of the
// settings, over a fake API: Window and tray first under App, the window's
// settings and the whole-library switches out of Background work (board
// 162); the switches of the background work are stored, each with the other
// as it is, and the key map is listed and searched.

import { fireEvent, screen, within } from "@testing-library/preact";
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

describe("Settings, where each setting is (board 162)", () => {
  it("lists Window and tray first under App, with the window's settings in it", async () => {
    await startedApp();
    await openSettingsAt("Window and tray");
    const nav = within(screen.getByRole("navigation", { name: "Sections of the settings" }));
    const app = nav.getByRole("heading", { name: "App" }).closest<HTMLElement>(".settings__group");
    const rows = within(app ?? document.body)
      .getAllByRole("button")
      .map((b) => b.textContent);
    expect(rows.slice(0, 2)).toEqual(["Window and tray", "Appearance"]);
    expect(await screen.findByRole("radiogroup", { name: "When the window is closed" })).toBeTruthy();
    expect(screen.getByRole("checkbox", { name: "Start with Windows, in the tray" })).toBeTruthy();
  });

  it("keeps the window's settings and the whole-library switches out of Background work", async () => {
    await startedApp();
    await openSettingsAt("Background work");
    await screen.findByRole("checkbox", { name: "Pause on battery" });
    expect(screen.queryByRole("group", { name: "When the window is closed" })).toBeNull();
    expect(screen.queryByRole("checkbox", { name: "Start with Windows, in the tray" })).toBeNull();
    expect(screen.queryByRole("switch", { name: "Describe the whole library in the background" })).toBeNull();
    expect(screen.queryByRole("switch", { name: "Suggest tags for the whole library in the background" })).toBeNull();
  });

  it("puts Suggest tags for the whole library in Tags", async () => {
    await startedApp();
    await openSettingsAt("Tags");
    expect(
      await screen.findByRole("switch", { name: "Suggest tags for the whole library in the background" }),
    ).toBeTruthy();
  });

  it("puts Describe the whole library in Models, in the description model's card", async () => {
    await startedApp();
    await openSettingsAt("Models");
    const card = await screen.findByRole("region", { name: "Describing pictures" });
    expect(within(card).getByRole("switch", { name: "Describe the whole library in the background" })).toBeTruthy();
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
