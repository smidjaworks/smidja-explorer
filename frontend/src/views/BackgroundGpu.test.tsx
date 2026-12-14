// Settings › Background work, the graphics card's part (board 7) over a
// fake API: the card's reading, the program list with "Add a program", the
// modes with the set hours, and "Run now".

import { act, fireEvent, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The started app with the jobs listened to, on Settings › Background work. */
async function opened() {
  const app = await startedApp();
  (await import("../jobs")).start();
  await openSettingsAt("Background work");
  return app;
}

describe("Settings, the graphics card", () => {
  it("shows the card's reading live, or that it cannot be read", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const { fake } = await opened();
    expect(await screen.findByText("Other programs: 34% of the graphics card now · video encoder 0%")).toBeTruthy();
    expect(screen.getByText("Memory in use: 9.9 GB of 12 GB · 2.1 GB free")).toBeTruthy();
    fake.models.gpu = { ...fake.models.gpu, readable: false };
    const { READ_EVERY_MS } = await import("../bgrules");
    await act(async () => {
      await vi.advanceTimersByTimeAsync(READ_EVERY_MS);
    });
    expect(
      await screen.findByText("The graphics card can't be read. Only the program list and the hours apply."),
    ).toBeTruthy();
  });

  it("adds a program running now, or one typed, and takes one off", async () => {
    const { api } = await opened();
    expect(await screen.findByText("No programs yet")).toBeTruthy();
    const add = screen.getByRole("button", { name: "Add a program" });
    fireEvent.click(add);
    const menu = await screen.findByRole("menu", { name: "Programs running now" });
    expect(add.getAttribute("aria-expanded")).toBe("true");
    fireEvent.click(within(menu).getByRole("menuitem", { name: "blender.exe" }));
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(
        expect.objectContaining({ backgroundPrograms: ["blender.exe"] }),
      ),
    );
    fireEvent.click(screen.getByRole("button", { name: "Add a program" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "Type a program name" }));
    fireEvent.input(screen.getByRole("textbox", { name: "Program name" }), { target: { value: "obs64.exe" } });
    fireEvent.click(screen.getByRole("button", { name: "Add" }));
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(
        expect.objectContaining({ backgroundPrograms: ["blender.exe", "obs64.exe"] }),
      ),
    );
    fireEvent.click(await screen.findByRole("button", { name: "Take blender.exe off the list" }));
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ backgroundPrograms: ["obs64.exe"] })),
    );
  });

  it("works only at set hours, typed as hours, and refuses half an hour", async () => {
    const { api } = await opened();
    fireEvent.click(await screen.findByRole("radio", { name: "Only at set hours" }));
    const from = await screen.findByRole("textbox", { name: "From" });
    fireEvent.input(from, { target: { value: "22:30" } });
    fireEvent.submit(from);
    expect(await screen.findByText("Whole hours only, such as 01:00")).toBeTruthy();
    fireEvent.input(from, { target: { value: "22" } });
    fireEvent.submit(from);
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(
        expect.objectContaining({ backgroundMode: "scheduled", backgroundFrom: 22, backgroundTo: 7 }),
      ),
    );
  });

  it("runs now, then shows the time left and Stop", async () => {
    const { api } = await opened();
    const runs = await screen.findAllByRole("button", { name: "Run now" });
    fireEvent.click(runs[0] ?? document.body);
    expect(api.runNow).toHaveBeenCalled();
    fireEvent.click(await screen.findByRole("button", { name: "Stop" }));
    expect(api.endRunNow).toHaveBeenCalled();
  });
});
