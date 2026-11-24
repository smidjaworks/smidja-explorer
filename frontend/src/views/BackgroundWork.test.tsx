// The background work's pill in the strip at the top, over a fake API.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The strip with the background work listened to, over a new fake API. */
async function drawn() {
  vi.resetModules();
  const api = vi.mocked(await import("../api"));
  const fake = controlsOf(api);
  fake.reset();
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
    fake.jobs(1, { pending: 0, running: 0, failed: 2, done: 0, paused: false });
    expect(screen.queryByRole("status")).toBeNull();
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
    fireEvent.click(await screen.findByRole("button", { name: "Pause" }));
    expect(api.pauseBackground).toHaveBeenCalled();
    expect(await screen.findByText("Paused by you")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Resume" }));
    expect(api.resumeBackground).toHaveBeenCalled();
    expect(await screen.findByText("Thumbnails 2 of 12")).toBeTruthy();
  });
});
