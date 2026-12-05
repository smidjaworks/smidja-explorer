// The file log in Settings › Files (design boards 7 and 56), over a fake
// API: where it is and how large, the reads, the warning while every read is
// on, Show in Explorer and Open the file log, and the banner while the log cannot be written.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The settings open on Files. */
async function opened() {
  const started = await startedApp();
  await openSettingsAt("Files");
  await screen.findByText("C:\\Users\\me\\AppData\\Local\\reflib\\logs\\files.jsonl");
  return started;
}

describe("Settings, file log", () => {
  it("says where the log is, how large, and shows it in Explorer", async () => {
    const { api } = await opened();
    expect(screen.getByText("2.4 MB · 3 older files, 100 MB at most")).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "Show in Explorer" }));
    await vi.waitFor(() => expect(api.revealFileLog).toHaveBeenCalled());
  });

  it("opens the file log in its own tab (board 62)", async () => {
    const { api } = await opened();
    const tabs = await import("../tabs");
    await import("../tabscreens"); // the file log's screen, which the settings alone do not load
    fireEvent.click(screen.getByRole("button", { name: "Open the file log" }));
    expect(tabs.fileLogShown()).toBe(true);
    await vi.waitFor(() => expect(api.fileLogEntries).toHaveBeenCalled());
  });

  it("stores the reads, and warns while every read is on", async () => {
    const { api } = await opened();
    const boot = await import("../boot");
    fireEvent.click(screen.getByRole("button", { name: "Every read" }));
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenCalledWith(expect.objectContaining({ fileLog: "every" })),
    );
    await screen.findByText(/Every read is on/);
    expect(boot.info.value?.settings.fileLog).toBe("every");
    fireEvent.click(screen.getByRole("button", { name: "Turn it off" }));
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenLastCalledWith(expect.objectContaining({ fileLog: "off" })),
    );
  });

  it("shows a banner across the app while the log cannot be written", async () => {
    const { api, fake } = await startedApp();
    const fl = await import("../filelog");
    const { FileLogBanner } = await import("./FileLogSettings");
    fl.listen();
    render(<FileLogBanner />);
    fake.fileLogState({ rev: 1, writable: false });
    await screen.findByText("The file log can't be written.");
    fireEvent.click(screen.getByRole("button", { name: "Show the data folder" }));
    await vi.waitFor(() => expect(api.openDataFolder).toHaveBeenCalled());
    fake.fileLogState({ rev: 2, writable: true });
    await vi.waitFor(() => expect(screen.queryByText("The file log can't be written.")).toBeNull());
  });
});
