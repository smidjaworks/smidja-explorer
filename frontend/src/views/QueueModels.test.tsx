// The pill and the queue in phase 4 (board 6) over a fake API: the model's
// count in the pill, why the models are held with "Run now", the backlog
// per model, "Pause for an hour", and the worker's models.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { DescribeProgress } from "../api";
import { controlsOf } from "../test/fakeApi";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const tagging: DescribeProgress = {
  rev: 1,
  paused: false,
  models: [
    { model: "siglip2-so400m", role: "embedder:image", pending: 0, running: 0, failed: 0, done: 412 },
    { model: "pixai-v0.9", role: "tagger:image", pending: 300, running: 12, failed: 0, done: 100 },
  ],
};
const idle = { light: "run", heavy: "run", heavyReason: "", override: "", untilMs: 0 };

/** The lines Go sends with the tagger at work, or held for the reason. */
const linesWith = (state: "working" | "held", reason = "") => [
  { kind: "thumbnail", done: 412, total: 412, lastMs: 1 },
  { kind: "describe", model: "siglip2-so400m", role: "embedder:image", done: 412, total: 412, lastMs: 1 },
  { kind: "describe", model: "pixai-v0.9", role: "tagger:image", state, reason, done: 100, total: 412, pending: 312 },
];

/** The strip and the queue, the thumbnails done and the tagger at work. */
async function drawn() {
  vi.resetModules();
  const api = vi.mocked(await import("../api"));
  const fake = controlsOf(api);
  fake.reset();
  const s = await import("../state");
  const tabs = await import("../tabs");
  const jobs = await import("../jobs");
  const work = await import("../modelwork");
  s.start(tabs.start);
  jobs.start();
  work.start();
  (await import("../queuelines")).start();
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
  await vi.waitFor(() => expect(work.progress.value).not.toBeNull());
  await (await import("../modelnames")).load();
  fake.lines(1, linesWith("working"));
  fake.describe(tagging);
  const { WindowStrip } = await import("./WindowStrip");
  const { Queue } = await import("./Queue");
  render(
    <>
      <WindowStrip />
      <Queue />
    </>,
  );
  return { api, fake };
}

describe("the models in the pill and the queue", () => {
  it("counts the tagger's files in the pill, and lists each model's backlog in the queue", async () => {
    await drawn();
    fireEvent.click(await screen.findByRole("button", { name: "Tags 100 of 412" }));
    const similarity = await screen.findByRole("region", { name: "Image similarity" });
    expect(within(similarity).getByText("SigLIP 2 so400m/16, 384 px")).toBeTruthy();
    expect(within(screen.getByRole("region", { name: "Tags" })).getByText("PixAI tagger v0.9")).toBeTruthy();
    expect(screen.getByText("100 of 412")).toBeTruthy();
    expect(screen.getByText("Working")).toBeTruthy();
    const worker = screen.getByText("Models loaded").closest("dl");
    expect(worker && within(worker).getByText("None")).toBeTruthy(); // no model loaded yet
    expect(screen.getByRole("heading", { level: 1 }).textContent).toBe("Reading the files with the models");
  });

  it("says why the models are held, and runs them now", async () => {
    const { api, fake } = await drawn();
    fake.heavy({ ...idle, heavy: "paused", heavyReason: "program:blender.exe" });
    fake.lines(2, linesWith("held", "program:blender.exe"));
    const pill = await screen.findByRole("button", { name: "Models held: blender.exe is running" });
    fireEvent.click(pill);
    expect((await screen.findByRole("heading", { level: 1 })).textContent).toBe("Models held: blender.exe is running");
    expect(screen.getByText("blender.exe is on your list of programs that hold the models.")).toBeTruthy();
    expect(screen.getByText("100 of 412")).toBeTruthy();
    expect(screen.getAllByText("Held: blender.exe is running")).toHaveLength(1); // the line; the pill and the heading name the models
    fireEvent.click(screen.getAllByRole("button", { name: "Run now" })[0] ?? pill);
    expect(api.runNow).toHaveBeenCalled();
    await vi.waitFor(() => expect(screen.getByRole("heading", { level: 1 }).textContent).toMatch(/^Running now · /));
  });

  it("says the models go on after a full-screen program closes, as board 85 does", async () => {
    const { fake } = await drawn();
    fake.heavy({ ...idle, heavy: "paused", heavyReason: "game" });
    fake.lines(2, linesWith("held", "game"));
    fireEvent.click(await screen.findByRole("button", { name: "Models held: a full-screen program is in front" }));
    expect((await screen.findByRole("heading", { level: 1 })).textContent).toBe(
      "Models held: a full-screen program is in front",
    );
    expect(screen.getByText("The models go on by themselves 2 min after it closes.")).toBeTruthy();
  });

  it("pauses for an hour, and resumes", async () => {
    const { api } = await drawn();
    fireEvent.click(await screen.findByRole("button", { name: "Tags 100 of 412" }));
    const heading = screen.getByRole("heading", { level: 1 }).closest<HTMLElement>(".queue__heading");
    if (!heading) throw new Error("no heading");
    fireEvent.click(within(heading).getByRole("button", { name: "Pause background work" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "Pause for an hour" }));
    expect(api.pauseFor).toHaveBeenCalled();
    await vi.waitFor(() =>
      expect(screen.getByRole("heading", { level: 1 }).textContent).toMatch(/^Paused for an hour · until /),
    );
    fireEvent.click(screen.getAllByRole("button", { name: "Resume" })[0] ?? document.body);
    expect(api.endPause).toHaveBeenCalled();
  });

  it("names the models the worker has loaded, and the card's memory", async () => {
    const { fake } = await drawn();
    fake.loaded(["pixai-v0.9"]);
    fireEvent.click(await screen.findByRole("button", { name: "Tags 100 of 412" }));
    expect(await screen.findByText("2.1 GB free of 12 GB")).toBeTruthy();
    const worker = screen.getByText("Models loaded").closest("dl");
    if (!worker) throw new Error("no worker");
    expect(within(worker).getByText("PixAI tagger v0.9")).toBeTruthy();
  });
});
