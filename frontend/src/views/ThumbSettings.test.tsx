// The thumbnail settings in Settings › Thumbnails, over a fake API: the size
// and the quality are stored as the settings offer them, and the refill
// shows how far it is while it runs.

import { fireEvent, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The settings open on "Thumbnails", with the background work listened to. */
async function opened() {
  const { api, fake } = await startedApp();
  const jobs = await import("../jobs");
  jobs.start();
  const set = await openSettingsAt("Thumbnails");
  await screen.findByRole("radiogroup", { name: "Thumbnail size" });
  return { api, fake, set };
}

const pressed = (name: string): string | null => screen.getByRole("radio", { name }).getAttribute("aria-checked");

describe("Settings, thumbnails", () => {
  it("shows the size and quality in use, the defaults until others are stored", async () => {
    await opened();
    expect(pressed("384 px")).toBe("true");
    expect(pressed("Balanced")).toBe("true");
    expect(pressed("512 px")).toBe("false");
  });

  it("stores a new size with the quality kept, and shows it once the Go side has it", async () => {
    const { api, set } = await opened();
    fireEvent.click(screen.getByRole("radio", { name: "512 px" }));
    expect(api.saveSettings).not.toHaveBeenCalled(); // asked first: every thumbnail is made again
    fireEvent.click(await screen.findByRole("button", { name: "Remake the thumbnails" }));
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenCalledWith(expect.objectContaining({ thumbSize: 512, thumbQuality: 80 })),
    );
    await vi.waitFor(() => expect(pressed("512 px")).toBe("true"));
    expect(set.thumbSize()).toBe(512);
  });

  it("stores a new quality with the size kept", async () => {
    const { api } = await opened();
    fireEvent.click(screen.getByRole("radio", { name: "Sharper" }));
    fireEvent.click(await screen.findByRole("button", { name: "Remake the thumbnails" }));
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenCalledWith(expect.objectContaining({ thumbSize: 384, thumbQuality: 90 })),
    );
  });

  it("changes nothing when the question is answered no", async () => {
    const { api } = await opened();
    fireEvent.click(screen.getByRole("radio", { name: "512 px" }));
    fireEvent.click(await screen.findByRole("button", { name: "Keep them as they are" }));
    await vi.waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(api.saveSettings).not.toHaveBeenCalled();
  });

  it("plays animations in the grid until the switch is turned off, and stores it", async () => {
    const { api } = await opened();
    const play = screen.getByRole("switch", { name: "Play animations in the grid" });
    expect(play.getAttribute("aria-checked")).toBe("true");
    fireEvent.click(play);
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenCalledWith(expect.objectContaining({ playAnimations: false })),
    );
    await vi.waitFor(() => expect(play.getAttribute("aria-checked")).toBe("false"));
  });

  it("says which ffmpeg the videos are read with, or that there is none (board 255)", async () => {
    const { api } = await startedApp();
    const { support } = await import("../videos");
    await openSettingsAt("Thumbnails");
    support.value = { rev: 1, source: "none", version: "" };
    expect(await screen.findByText("Not set up")).toBeTruthy();
    const play = screen.getByRole("switch", { name: "Play videos in the grid" });
    expect(play.hasAttribute("disabled") || play.getAttribute("aria-disabled") === "true").toBe(true);
    expect(screen.getByText("This needs video support, above.")).toBeTruthy();
    support.value = { rev: 2, source: "path", version: "8.0.1" };
    expect(await screen.findByText("Using the ffmpeg on this computer")).toBeTruthy();
    expect(screen.getByText("8.0.1")).toBeTruthy();
    fireEvent.click(play);
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenCalledWith(expect.objectContaining({ playVideos: false })),
    );
  });

  it("stores nothing when the choice in use is clicked again", async () => {
    const { api } = await opened();
    fireEvent.click(screen.getByRole("radio", { name: "384 px" }));
    fireEvent.click(screen.getByRole("radio", { name: "Balanced" }));
    await Promise.resolve();
    expect(api.saveSettings).not.toHaveBeenCalled();
  });

  it("shows how far the refill is while it runs, and nothing after", async () => {
    const { fake } = await opened();
    expect(screen.queryByRole("progressbar")).toBeNull();
    fake.jobs(1, { pending: 90, running: 2, failed: 0, done: 8, paused: false, refill: true });
    expect(await screen.findByText("Remaking thumbnails · 8 of 100")).toBeTruthy();
    fake.jobs(2, { pending: 90, running: 0, failed: 0, done: 10, paused: true, refill: true });
    expect(await screen.findByText("Remaking thumbnails, paused · 10 of 100")).toBeTruthy();
    fake.jobs(3, { pending: 0, running: 0, failed: 0, done: 0, paused: false });
    await vi.waitFor(() => expect(screen.queryByRole("progressbar")).toBeNull());
  });

  it("shows no refill for a backlog of new files", async () => {
    const { fake } = await opened();
    fake.jobs(1, { pending: 40, running: 2, failed: 0, done: 8, paused: false });
    await vi.waitFor(() => expect(screen.queryByText(/Remaking thumbnails/)).toBeNull());
  });
});

describe("Settings, clean-up of the thumbnails", () => {
  it("offers every day, week or month, every week until another is stored", async () => {
    const { api } = await opened();
    const cleanup = within(screen.getByRole("radiogroup", { name: "Clean up thumbnails" }));
    const inCleanup = (name: string) => cleanup.getByRole("radio", { name }).getAttribute("aria-checked");
    expect(inCleanup("Every week")).toBe("true");
    fireEvent.click(cleanup.getByRole("radio", { name: "Every month" }));
    await vi.waitFor(() =>
      expect(api.saveSettings).toHaveBeenCalledWith(expect.objectContaining({ thumbCleanup: "month" })),
    );
    await vi.waitFor(() => expect(inCleanup("Every month")).toBe("true"));
  });

  it("says when nothing was cleaned up yet, and what the last run did", async () => {
    const { fake } = await opened();
    expect(await screen.findByText("Not cleaned up yet.")).toBeTruthy();
    fake.cleanup({ running: false, lastMs: Date.UTC(2026, 10, 25, 12), files: 1204, bytes: 84 * 1024 * 1024 });
    expect(await screen.findByText("Last cleaned Nov 25, 2026: 1,204 thumbnails, 84 MB")).toBeTruthy();
    fake.cleanup({ running: false, lastMs: Date.UTC(2026, 10, 26, 12), files: 1, bytes: 2048 });
    expect(await screen.findByText("Last cleaned Nov 26, 2026: 1 thumbnail, 2 kB")).toBeTruthy();
  });

  it("runs a clean-up now, and the button waits while one runs", async () => {
    const { api, fake } = await opened();
    const button = (): HTMLButtonElement => screen.getByRole("button", { name: "Clean up now" });
    fake.cleanup({ running: true, lastMs: 0, files: 0, bytes: 0 });
    expect(await screen.findByText("Cleaning up thumbnails…")).toBeTruthy();
    expect(button().disabled).toBe(true);
    fake.cleanup({ running: false, lastMs: 0, files: 0, bytes: 0 });
    await vi.waitFor(() => expect(button().disabled).toBe(false));
    fireEvent.click(button());
    await vi.waitFor(() => expect(api.cleanUpThumbs).toHaveBeenCalledTimes(1));
    expect(await screen.findByText("Last cleaned Nov 25, 2026: 0 thumbnails, 0 bytes")).toBeTruthy();
  });
});
