// The background work's pill in the strip at the top, over a fake API.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { freshApi } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The strip with the background work listened to, over a new fake API. */
async function drawn() {
  const { api, fake } = await freshApi();
  const jobs = await import("../jobs");
  const { WindowStrip } = await import("./WindowStrip");
  jobs.start();
  render(<WindowStrip />);
  return { api, fake, jobs };
}

describe("the background work's pill", () => {
  it("is not there while there is no backlog", async () => {
    const { fake } = await drawn();
    expect(screen.queryByRole("status")).toBeNull();
    fake.jobs(1, { pending: 0, running: 0, failed: 0, done: 0, paused: false });
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("counts the files that could not be processed once the backlog is done", async () => {
    const { fake } = await drawn();
    fake.jobs(1, { pending: 0, running: 0, failed: 2, done: 9, paused: false });
    expect(await screen.findByRole("button", { name: "2 files could not be processed" })).toBeTruthy();
  });

  it("counts the thumbnails, and leaves out an older event", async () => {
    const { fake } = await drawn();
    fake.jobs(2, { pending: 30, running: 2, failed: 0, done: 380, paused: false });
    expect(await screen.findByText("Thumbnails 380 of 412")).toBeTruthy();
    fake.jobs(1, { pending: 400, running: 0, failed: 0, done: 0, paused: false });
    expect(screen.getByText("Thumbnails 380 of 412")).toBeTruthy();
    fake.jobs(3, { pending: 0, running: 0, failed: 0, done: 412, paused: false });
    await vi.waitFor(() => expect(screen.queryByRole("status")).toBeNull());
  });

  it("pauses and resumes", async () => {
    const { api, fake } = await drawn();
    fake.jobs(1, { pending: 10, running: 0, failed: 0, done: 2, paused: false });
    fireEvent.click(await screen.findByRole("button", { name: "Pause background work" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "Pause until I resume" }));
    expect(api.pauseBackground).toHaveBeenCalled();
    expect(await screen.findByText("Paused until you resume")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Resume" }));
    expect(api.resumeBackground).toHaveBeenCalled();
    expect(await screen.findByText("Thumbnails 2 of 12")).toBeTruthy();
  });

  it("says why the app holds the work, with no action, while there is work", async () => {
    const { fake } = await drawn();
    fake.jobs(1, { pending: 10, running: 0, failed: 0, done: 2, paused: true });
    fake.governor("game");
    expect(await screen.findByText("Held: a full-screen program is in front")).toBeTruthy();
    // Its only button is its words, which open the queue: nothing to pause or resume.
    expect(
      within(screen.getByRole("status"))
        .getAllByRole("button")
        .map((b) => b.textContent),
    ).toEqual(["Held: a full-screen program is in front"]);
    fake.governor("battery");
    expect(await screen.findByText("Held: the computer is on battery")).toBeTruthy();
    // On battery the pill offers Run now, which asks first (board 61).
    expect(
      within(screen.getByRole("status"))
        .getAllByRole("button")
        .map((b) => b.textContent),
    ).toEqual(["Held: the computer is on battery", "Run now"]);
    fake.governor("");
    expect(await screen.findByText("Thumbnails 2 of 12")).toBeTruthy();
    fake.governor("game");
    fake.jobs(2, { pending: 0, running: 0, failed: 0, done: 12, paused: true });
    await vi.waitFor(() => expect(screen.queryByRole("status")).toBeNull());
  });
});
