// The switch for hidden and system files in the settings (board 7), over a
// fake API: it is stored, and what is on screen is read again.

import { fireEvent, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

describe("Settings, hidden files", () => {
  it("stores the switch and reads the open folder, the tree and the library counts again", async () => {
    const { api, s } = await startedApp();
    const set = await openSettingsAt();
    const box = await screen.findByRole("checkbox", { name: "Show hidden and system files" });
    if (!(box instanceof HTMLInputElement)) throw new Error("the switch is not a checkbox");
    expect(box.checked).toBe(false);
    api.openDir.mockClear();
    api.children.mockClear();
    api.filesIn.mockClear();
    api.libraryDirs.mockClear();

    fireEvent.click(box);
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ showHidden: true })),
    );
    await vi.waitFor(() => expect(set.showHidden()).toBe(true));
    await vi.waitFor(() => expect(api.openDir).toHaveBeenCalledWith(s.location.value?.dir.id));
    await vi.waitFor(() => expect(api.filesIn).toHaveBeenCalled());
    await vi.waitFor(() => expect(api.children).toHaveBeenCalled());
    await vi.waitFor(() => expect(api.libraryDirs).toHaveBeenCalled());
    await vi.waitFor(() => expect(box.checked).toBe(true));

    fireEvent.click(box);
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ showHidden: false })),
    );
    await vi.waitFor(() => expect(set.showHidden()).toBe(false));
  });

  it("stores the switch for this app's metadata files and reads the open folder again (board 118)", async () => {
    const { api, s } = await startedApp();
    const set = await openSettingsAt();
    const box = await screen.findByRole("checkbox", { name: "Show this app's metadata files (.reflib.json)" });
    api.filesIn.mockClear();
    fireEvent.click(box);
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ showAppFiles: true })),
    );
    await vi.waitFor(() => expect(set.showAppFiles()).toBe(true));
    await vi.waitFor(() => expect(api.openDir).toHaveBeenCalledWith(s.location.value?.dir.id));
  });
});
