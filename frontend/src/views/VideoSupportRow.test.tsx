// Video support in Settings › Thumbnails (board 255), over a fake API: what
// the row says and offers at each state of the download.

import { fireEvent, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { VideoDownload, VideoSupport } from "../api";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The settings open on Thumbnails, with an ffmpeg in use and a download in a state. */
async function opened(source: string, download: Partial<VideoDownload> = {}) {
  const { api, fake } = await startedApp();
  const { support } = await import("../videos");
  fake.models.video = { ...fake.models.video, ...download };
  await openSettingsAt("Thumbnails");
  let rev = 0;
  const read = (next: string): VideoSupport => (support.value = { rev: ++rev, source: next, version: "8.1.3" });
  read(source);
  const change = (next: Partial<VideoDownload>): void => {
    fake.models.video = { ...fake.models.video, ...next };
    const { state, done, total } = fake.models.video;
    fake.modelsChanged({ id: "ffmpeg", state, done, total, rev: 0 });
  };
  return { api, read, change };
}

const button = (name: string): Promise<HTMLElement> => screen.findByRole("button", { name });

describe("Settings, video support", () => {
  it("offers the download, says what it is first, and downloads once agreed", async () => {
    const { api } = await opened("none");
    fireEvent.click(await button("Download…"));
    expect(await screen.findByText("Download video support?")).toBeTruthy();
    expect(
      screen.getByText(/about 78 MB.*about 161 MB on disk.*github\.com\/FFmpeg-Builds\/FFmpeg-Builds.*LGPL/),
    ).toBeTruthy();
    expect(api.downloadModel).not.toHaveBeenCalled();
    fireEvent.click(await button("Download"));
    await vi.waitFor(() => expect(api.downloadModel).toHaveBeenCalledWith("ffmpeg", "key-ffmpeg"));
  });

  it("downloads nothing when the question is cancelled", async () => {
    const { api } = await opened("none");
    fireEvent.click(await button("Download…"));
    fireEvent.click(await button("Cancel"));
    await vi.waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(api.downloadModel).not.toHaveBeenCalled();
  });

  it("offers ours quietly beside this computer's ffmpeg", async () => {
    await opened("path");
    expect(await button("Download ours instead…")).toBeTruthy();
    expect(screen.getByText("Using the ffmpeg on this computer")).toBeTruthy();
  });

  it("shows how far the download is and gives it up, then the ffmpeg in use", async () => {
    const { api, read, change } = await opened("none", { state: "downloading", done: 31 * 1024 * 1024 });
    expect(await screen.findByText("31 MB of 78 MB")).toBeTruthy();
    expect(screen.getByText("from github.com")).toBeTruthy();
    fireEvent.click(await button("Cancel"));
    await vi.waitFor(() => expect(api.cancelVideoPack).toHaveBeenCalledTimes(1));
    expect(await button("Download…")).toBeTruthy();
    change({ state: "ready" });
    read("pack");
    expect(await screen.findByText("Using the downloaded ffmpeg")).toBeTruthy();
    expect(screen.getByText("8.1.3, 161 MB on disk")).toBeTruthy();
  });

  it("removes the downloaded one once agreed, its files to the recycle bin", async () => {
    const { api } = await opened("pack", { state: "ready" });
    await (await import("../settings")).setAllowDelete(true);
    fireEvent.click(await button("Remove…"));
    expect(await screen.findByText("Its files (161 MB) go to the recycle bin.")).toBeTruthy();
    fireEvent.click(await button("Remove"));
    await vi.waitFor(() => expect(api.removeModel).toHaveBeenCalledWith("ffmpeg"));
  });

  it("says where the files stay while deleting is off", async () => {
    const { api } = await opened("pack", { state: "ready" });
    fireEvent.click(await button("Remove…"));
    expect(await screen.findByText("J:\\Models\\ffmpeg\\8.1.3")).toBeTruthy();
    fireEvent.click(await button("Remove from the list"));
    await vi.waitFor(() => expect(api.removeModel).toHaveBeenCalledWith("ffmpeg"));
  });

  /** A newer ffmpeg beside the one in use, in a state. */
  const newer = (over: Partial<VideoDownload> = {}): VideoDownload => ({
    id: "ffmpeg-9",
    name: "ffmpeg 9.0 for videos",
    version: "9.0-20270131",
    sizeBytes: 80 * 1024 * 1024,
    diskBytes: 165 * 1024 * 1024,
    licenceKey: "key-ffmpeg-9",
    page: "https://github.com/FFmpeg-Builds/FFmpeg-Builds",
    dir: "",
    state: "",
    detail: "",
    done: 0,
    total: 80 * 1024 * 1024,
    update: null,
    ...over,
  });

  it("offers a newer one beside the one in use, and downloads it once agreed", async () => {
    const { api } = await opened("pack", { state: "ready", update: newer() });
    expect(await screen.findByText("A newer ffmpeg can be downloaded")).toBeTruthy();
    expect(screen.getByText("Using the downloaded ffmpeg")).toBeTruthy();
    expect(await button("Remove…")).toBeTruthy();
    fireEvent.click(await button("Update…"));
    expect(
      await screen.findByText(/ffmpeg 9\.0-20270131, about 80 MB.*The one you have is used until then/),
    ).toBeTruthy();
    expect(screen.getByText("J:\\Models\\ffmpeg\\8.1.3")).toBeTruthy();
    expect(api.downloadModel).not.toHaveBeenCalled();
    fireEvent.click(await button("Update"));
    await vi.waitFor(() => expect(api.downloadModel).toHaveBeenCalledWith("ffmpeg-9", "key-ffmpeg-9"));
    expect(api.removeModel).not.toHaveBeenCalled();
  });

  it("shows how far the update is, tries a stopped one again, and gives it up, the old one in use", async () => {
    const { api, change } = await opened("pack", {
      state: "ready",
      update: newer({ state: "downloading", done: 20 * 1024 * 1024 }),
    });
    expect(await screen.findByText("20 MB of 80 MB")).toBeTruthy();
    expect(screen.getByText("Using the downloaded ffmpeg")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Remove…" })).toBeNull();
    change({ update: newer({ state: "paused", detail: "network" }) });
    fireEvent.click(await button("Try again"));
    await vi.waitFor(() => expect(api.resumeModel).toHaveBeenCalledWith("ffmpeg-9"));
    fireEvent.click(await button("Cancel"));
    await vi.waitFor(() => expect(api.cancelVideoPack).toHaveBeenCalledTimes(1));
    expect(await button("Update…")).toBeTruthy();
  });

  it("says why a download failed or stopped, and tries again", async () => {
    const { api, change } = await opened("none", { state: "failed", detail: "sha256:ffmpeg.zip" });
    expect(await screen.findByText("The download was damaged and has been thrown away")).toBeTruthy();
    fireEvent.click(await button("Try again"));
    await vi.waitFor(() => expect(api.retryModel).toHaveBeenCalledWith("ffmpeg"));
    change({ state: "paused", detail: "network" });
    expect(await screen.findByText("there is no connection")).toBeTruthy();
    fireEvent.click(await button("Try again"));
    await vi.waitFor(() => expect(api.resumeModel).toHaveBeenCalledWith("ffmpeg"));
    change({ state: "failed", detail: "pack_file:ffmpeg.exe" });
    expect(await screen.findByText("ffmpeg.exe is not the file that was downloaded")).toBeTruthy();
  });

  it("offers nothing where there is no download for this system", async () => {
    await opened("none", { id: "" });
    expect(await screen.findByText("Not set up")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Download…" })).toBeNull();
  });
});
