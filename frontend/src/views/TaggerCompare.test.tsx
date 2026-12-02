// The comparison of the taggers as drawn (board 47), over the fake API:
// asked before it runs, its progress with Stop, the report per kind with
// "Not given", the groups that open as a view, Keep and Make the default.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { beforeAll, describe, expect, it, vi } from "vitest";
import type { Model, TaggerComparison } from "../api";
import { startedApp } from "../test/app";
import { idle, noReport } from "../test/fakeCompare";
import { modelOf, modelsStateOf } from "../test/fakeModels";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const pixai = modelOf({ id: "pixai", name: "PixAI", state: "ready", active: ["tagger:image"] });
const wd = modelOf({ id: "wd", name: "WD", state: "ready" });

/** The report of board 47, smaller: characters and general, WD with no characters. */
const report = (): TaggerComparison => ({
  ...noReport(),
  atMs: Date.UTC(2026, 10, 30, 15, 12),
  active: { id: "pixai", name: "PixAI" },
  candidate: { id: "wd", name: "WD" },
  files: 2000,
  seed: 47,
  kinds: [
    {
      kind: "character",
      confirmed: 100,
      rejected: 0,
      unknown: 4,
      active: { right: 84, wrong: 16, given: true },
      candidate: { right: 0, wrong: 0, given: false },
    },
    {
      kind: "general",
      confirmed: 200,
      rejected: 100,
      unknown: 0,
      active: { right: 150, wrong: 50, given: true },
      candidate: { right: 100, wrong: 0, given: true },
    },
  ],
  all: {
    kind: "",
    confirmed: 300,
    rejected: 100,
    unknown: 4,
    active: { right: 234, wrong: 66, given: true },
    candidate: { right: 100, wrong: 0, given: true },
  },
  groups: [{ kind: "character", what: "found", tagger: "active", count: 2, files: [201, 202] }],
});

/** The app with the comparison's tab open over these models and answers. */
async function drawn(list: Model[], answered: Record<string, number>, last: TaggerComparison | null = null) {
  const { api, fake } = await startedApp(async () => {
    const controls = (await import("../test/fakeApi")).controlsOf(await import("../api"));
    controls.models.state = modelsStateOf(list);
    controls.models.answered = answered;
    if (last) controls.compare.report = last;
  });
  await (await import("../models")).load();
  const tabs = await import("../tabs");
  const { App } = await import("./App");
  render(<App />);
  tabs.openCompare();
  const region = within(await screen.findByRole("region", { name: "Compare taggers" }));
  return { api, fake, tabs, region };
}

describe("the comparison of the taggers", () => {
  // The first import of the whole app is slow when every test file runs at
  // once; it is paid here, not inside the first test's time.
  beforeAll(async () => {
    await import("./App");
  }, 60_000);

  it("runs only once the owner says Compare in the question", async () => {
    const { api, region } = await drawn([pixai, wd], { general: 250 });
    fireEvent.click(await region.findByRole("button", { name: "Compare" }));
    const dialog = within(await screen.findByRole("dialog", { name: "Compare the taggers on your answers?" }));
    expect(dialog.getByText("WD, installed")).toBeTruthy();
    expect(api.compareTaggers).not.toHaveBeenCalled();
    fireEvent.click(dialog.getByRole("button", { name: "Compare" }));
    await vi.waitFor(() => expect(api.compareTaggers).toHaveBeenCalledWith("wd"));
  });

  it("shows how far each tagger has read, and Stop stops it", async () => {
    const { api, fake, region } = await drawn([pixai, wd], { general: 250 });
    await region.findByText("No comparison yet");
    fake.compared({
      ...idle(),
      rev: 5,
      state: "running",
      active: "pixai",
      candidate: "wd",
      files: 2000,
      activeRead: 2000,
      candidateRead: 1240,
    });
    expect(await region.findByText("Comparing taggers 3,240 of 4,000")).toBeTruthy();
    expect(region.getByText("Comparing · PixAI 2,000 of 2,000 · WD 1,240 of 2,000")).toBeTruthy();
    fireEvent.click(region.getByRole("button", { name: "Stop" }));
    await vi.waitFor(() => expect(api.cancelComparison).toHaveBeenCalled());
    fake.compared({ ...idle(), rev: 6, state: "held", files: 2000, activeRead: 16 });
    expect(await region.findByText("Comparing taggers, held · 16 of 4,000")).toBeTruthy();
  });

  it("reads the report when a run ends", async () => {
    const { fake, region } = await drawn([pixai, wd], { general: 250 });
    fake.compared({ ...idle(), rev: 1, state: "running", files: 2000 });
    await region.findByText("Comparing taggers 0 of 4,000");
    fake.compare.report = report();
    fake.compared({ ...idle(), rev: 2 });
    expect(await region.findByText("PixAI against WD")).toBeTruthy();
  });

  it("gives right and found per kind, and says Not given for a kind a tagger lacks", async () => {
    const { region } = await drawn([pixai, wd], { general: 250 }, report());
    const table = within(await region.findByRole("table", { name: "Each tagger's score per kind" }));
    const rows = table.getAllByRole("row");
    expect(rows.map((r) => r.textContent)).toEqual([
      "KindYour answersPixAI rightPixAI foundWD rightWD found",
      "Characters10084%84%Not givenNot given",
      "General30075%75%100%50%",
      "All40078%78%100%33%",
    ]);
    expect(region.getByText("4 of your confirmed tags are ones neither tagger knows.")).toBeTruthy();
  });

  it("opens a group as a view of its files", async () => {
    const { api, tabs, region } = await drawn([pixai, wd], { general: 250 }, report());
    fireEvent.click(await region.findByRole("button", { name: /Characters only PixAI found/ }));
    await vi.waitFor(() => expect(api.rows).toHaveBeenCalledWith([201, 202]));
    await vi.waitFor(() => expect(tabs.activeTab()?.kind).toBe("similar"));
    expect(await screen.findByRole("region", { name: "Characters only PixAI found" })).toBeTruthy();
  });

  it("keeps the tagger, or makes the other the default through the switch of Models", async () => {
    const { api, region } = await drawn([pixai, wd], { general: 250 }, report());
    fireEvent.click(await region.findByRole("button", { name: "Keep PixAI as default" }));
    expect(await screen.findByText("PixAI stays the tagger.")).toBeTruthy();
    expect(api.selectModel).not.toHaveBeenCalled();
    fireEvent.click(region.getByRole("button", { name: "Make WD the default" }));
    await vi.waitFor(() => expect(api.selectModel).toHaveBeenCalledWith("tagger:image", "wd"));
    expect(await screen.findByText("WD is the tagger now. Files are tagged again in the background.")).toBeTruthy();
  });

  it("says why a start was refused", async () => {
    const { fake, region } = await drawn([pixai, wd], { general: 250 });
    fake.compare.refuse = "compare_running";
    fireEvent.click(await region.findByRole("button", { name: "Compare" }));
    const dialog = within(await screen.findByRole("dialog"));
    fireEvent.click(dialog.getByRole("button", { name: "Compare" }));
    expect(await region.findByText("A comparison of the taggers runs already.")).toBeTruthy();
  });
});
