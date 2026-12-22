// A tag put on by itself as drawn (board 262), over a fake API: the switch,
// the percentage and its count, the question with the least sure files, the
// runs with Take back, the filter, and the mark in the viewer's tags.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { AutoRule, TagOnFile } from "../api";
import { startedApp } from "../test/app";
import { fileRow } from "../test/fakeApi";
import { noFaceScoring } from "../test/fakeModels";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** 40 files from 50 per cent, 3 from 95, none from 99. */
const COUNTS = Array.from({ length: 50 }, (_, i) => (i <= 40 ? 40 : i <= 45 ? 3 : 0));

/** The manager open on "coat", which has a description; the fake keeps its rule. */
async function opened(rule?: Partial<AutoRule>) {
  const app = await startedApp(async (api) => {
    await api.addNewTag([101], "coat");
    await api.addNewTag([102], "hat");
    await api.addNewTag([101], "medium:photo");
  });
  const { api } = app;
  const coat = (await api.tags()).find((x) => x.name === "coat")?.id ?? 0;
  await api.setTagDescription(coat, "a coat\na long jacket");
  let rules: AutoRule[] = rule ? [{ tag: coat, percent: 95, on: false, sure: false, ...rule }] : [];
  vi.mocked(api.autoRules).mockImplementation(async () => rules);
  vi.mocked(api.setAutoRule).mockImplementation(async (r) => void (rules = [r]));
  vi.mocked(api.autoWould).mockImplementation(((_tag: number, _percent: number, _sure: boolean, limit: number) =>
    Promise.resolve({
      counts: COUNTS,
      files: [fileRow(101), fileRow(102)].slice(0, limit),
      scores: [0.95, 0.97],
    })) as never);
  vi.mocked(api.tagScoring).mockResolvedValue({ embedder: "m", minExamples: 5, tags: [], faces: noFaceScoring() });
  await vi.waitFor(() => expect(app.boot.info.value).not.toBeNull());
  const tabs = await import("../tabs");
  tabs.start(app.boot.info.value);
  await (await import("../tagging")).readVocabulary();
  const tr = await import("../tagrules");
  await tr.load();
  const tm = await import("../tagmanager");
  const { TagManager } = await import("./TagManager");
  tabs.openTags();
  render(<TagManager />);
  await screen.findByRole("grid", { name: "Tags" });
  tm.choose(coat);
  await screen.findByRole("switch", { name: "Put on by itself" });
  return { ...app, coat, tm, tr };
}

const percent = (): HTMLElement => screen.getByRole("textbox", { name: "From (%)" });
const toggle = (): HTMLElement => screen.getByRole("switch", { name: "Put on by itself" });

describe("a tag put on by itself", () => {
  it("is off at 95 at first, and the count follows the percentage typed", async () => {
    const { api } = await opened();
    expect(toggle().getAttribute("aria-checked")).toBe("false");
    await screen.findByText("Would tag 3 files now.");
    fireEvent.input(percent(), { target: { value: "60" } });
    await screen.findByText("Would tag 40 files now.");
    fireEvent.input(percent(), { target: { value: "100" } });
    await screen.findByText("Type a whole number from 50 to 99.");
    expect(api.setAutoRule).not.toHaveBeenCalled();
  });

  it("asks before it tags files, and stores the rule on yes only", async () => {
    const { api, coat } = await opened();
    fireEvent.click(toggle());
    const dialog = await screen.findByRole("dialog", { name: "Put “coat” on 3 files?" });
    expect(within(dialog).getByText("2 of 3 files shown")).toBeTruthy();
    fireEvent.click(within(dialog).getByRole("button", { name: "Cancel" }));
    await vi.waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(api.setAutoRule).not.toHaveBeenCalled();
    fireEvent.click(toggle());
    fireEvent.click(await screen.findByRole("button", { name: "Tag 3 files" }));
    await vi.waitFor(() =>
      expect(api.setAutoRule).toHaveBeenCalledWith({ tag: coat, percent: 95, on: true, sure: false }),
    );
    await vi.waitFor(() => expect(toggle().getAttribute("aria-checked")).toBe("true"));
  });

  it("offers no choice for a tag with one score", async () => {
    await opened();
    await screen.findByText("Would tag 3 files now.");
    expect(screen.queryByRole("radiogroup", { name: "How to decide" })).toBeNull();
    expect(screen.queryByText("How to decide")).toBeNull();
  });

  it("offers Balanced or Extra sure where the app's scoring says what a medium is, and counts for the choice", async () => {
    const { api, tm } = await opened();
    const photo = (await api.tags()).find((x) => x.name === "photo" && x.type === "medium")?.id ?? 0;
    vi.mocked(api.tagScoring).mockResolvedValue({
      embedder: "m",
      minExamples: 5,
      tags: [{ tag: photo, rule: "trained", positives: 0, negatives: 0, fittedMs: 1, suggestsAt: 0.6, due: false }],
      faces: noFaceScoring(),
    });
    await (await import("../tagscoring")).load();
    vi.mocked(api.autoWould).mockImplementation(((_t: number, _p: number, sure: boolean) =>
      Promise.resolve({ counts: COUNTS.map((n) => (sure ? Math.floor(n / 2) : n)), files: [], scores: [] })) as never);
    tm.choose(photo);
    await screen.findByText("Two scores made into one. Finds the most.");
    await screen.findByText("Would tag 3 files now.");
    fireEvent.click(screen.getByRole("radio", { name: "Extra sure" }));
    await vi.waitFor(() =>
      expect(api.setAutoRule).toHaveBeenCalledWith({ tag: photo, percent: 95, on: false, sure: true }),
    );
    await screen.findByText("Would tag 1 file now.");
  });

  it("stores a rule that would tag nothing, and one that is off, without asking", async () => {
    const { api, coat } = await opened({ percent: 99 });
    fireEvent.input(percent(), { target: { value: "98" } });
    fireEvent.submit(percent());
    await vi.waitFor(() =>
      expect(api.setAutoRule).toHaveBeenCalledWith({ tag: coat, percent: 98, on: false, sure: false }),
    );
    await vi.waitFor(() => expect(percent()).toHaveProperty("value", "98"));
    fireEvent.click(toggle());
    await vi.waitFor(() =>
      expect(api.setAutoRule).toHaveBeenLastCalledWith({ tag: coat, percent: 98, on: true, sure: false }),
    );
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("goes by the number typed when the switch is pressed straight after", async () => {
    await opened();
    fireEvent.input(percent(), { target: { value: "60" } });
    fireEvent.click(toggle());
    await screen.findByRole("dialog", { name: "Put “coat” on 40 files?" });
  });

  it("asks again when a rule that is on is lowered, and puts the number back on Cancel", async () => {
    const { api } = await opened({ percent: 97, on: true });
    fireEvent.input(percent(), { target: { value: "60" } });
    fireEvent.submit(percent());
    const dialog = await screen.findByRole("dialog", { name: "Put “coat” on 40 files?" });
    fireEvent.click(within(dialog).getByRole("button", { name: "Cancel" }));
    await vi.waitFor(() => expect(percent()).toHaveProperty("value", "97"));
    expect(api.setAutoRule).not.toHaveBeenCalled();
  });

  it("lists its runs, each taken back", async () => {
    const { api, coat, tr } = await opened({ on: true });
    vi.mocked(api.autoRuns).mockResolvedValue([{ atMs: 1797928253000, files: 68 }]);
    await tr.loadTag(coat);
    fireEvent.click(await screen.findByRole("button", { name: "Take back" }));
    await vi.waitFor(() => expect(api.takeBackAutoRun).toHaveBeenCalledWith(coat, 1797928253000));
  });

  it("the list can be kept to the tags with a rule that is on", async () => {
    const { tm } = await opened({ on: true });
    const rows = (): number => within(screen.getByRole("grid", { name: "Tags" })).getAllByRole("row").length;
    expect(rows()).toBeGreaterThan(2);
    tm.list.filter("rule", "on");
    await vi.waitFor(() => expect(rows()).toBe(2)); // the header and "coat"
  });

  it("knows a tag a rule put on from one the owner agreed to", async () => {
    const { tr } = await opened();
    const on = (producers: string[]): TagOnFile => ({
      tag: 1,
      name: "coat",
      type: "general",
      state: "confirmed",
      score: 0.96,
      producers,
    });
    expect(tr.ruleMade(on(["classifier", "auto_tag"]))).toBe(true);
    expect(tr.ruleMade(on(["classifier", "auto_tag", "manual"]))).toBe(false);
  });
});
