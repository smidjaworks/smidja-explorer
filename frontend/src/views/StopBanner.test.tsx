// What stops the background work, at the foot of the open folder and in the
// pill (design board 28), over a fake API.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The open folder and the strip, with the state and the background work listened to. */
async function drawn() {
  const { api, fake } = await startedApp();
  const boot = await import("../boot");
  const jobs = await import("../jobs");
  const { Folder } = await import("./Folder");
  const { WindowStrip } = await import("./WindowStrip");
  const { DamagedBanner } = await import("./StopBanner");
  jobs.start();
  await vi.waitFor(() => expect(boot.info.value).not.toBeNull());
  render(
    <>
      <WindowStrip />
      <DamagedBanner />
      <Folder />
    </>,
  );
  return { api, fake };
}

describe("the stop banner", () => {
  it("is not there while the work runs", async () => {
    await drawn();
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("names the full drive, and goes once Try again works", async () => {
    const { api, fake } = await drawn();
    fake.governor("disk_full");
    const banner = await screen.findByRole("alert");
    expect(banner.textContent).toContain("The data drive is full.");
    expect(banner.textContent).toContain("Free some space on C:, then try again.");
    expect(screen.getByText("Stopped: the data drive is full")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(api.tryWritesAgain).toHaveBeenCalled();
    await vi.waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
  });

  it("says a write failed", async () => {
    const { fake } = await drawn();
    fake.governor("write_failed");
    expect((await screen.findByRole("alert")).textContent).toContain("Changes could not be saved.");
    expect(screen.getByText("Stopped: changes could not be saved")).toBeTruthy();
  });

  it("offers a restart when the worker gave up", async () => {
    const { api, fake } = await drawn();
    fake.workerState("failed");
    expect((await screen.findByRole("alert")).textContent).toContain("Thumbnails and model work have stopped:");
    expect(screen.getByText("Stopped: the image engine crashed too often")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Restart" }));
    expect(api.restartWorker).toHaveBeenCalled();
    await vi.waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
  });

  it("says the library is damaged once, over every tab, with Export now and a restart as the ways out", async () => {
    const { fake } = await drawn();
    fake.governor("disk_full");
    fake.governor("library_damaged");
    const banner = await screen.findByRole("alert");
    expect(banner.textContent).toContain("The library file is damaged.");
    expect(banner.textContent).toContain("Export your work, then restart to choose what to do.");
    expect(screen.getByRole("button", { name: "Export now" })).toBeTruthy();
    expect(screen.getAllByRole("alert")).toHaveLength(1);
    expect(screen.queryByRole("button", { name: "Try again" })).toBeNull();
    expect(screen.getByText("Stopped: the library file is damaged")).toBeTruthy();
  });

  it("shows the most serious stop when several apply", async () => {
    const { fake } = await drawn();
    fake.workerState("failed");
    fake.governor("disk_full");
    const banner = await screen.findByText("The data drive is full.");
    expect(banner).toBeTruthy();
    expect(screen.getAllByRole("alert")).toHaveLength(1);
  });
});
