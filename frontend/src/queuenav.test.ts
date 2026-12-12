// The Queue's sections (board 110): stepping, the section at the page's
// top, and the folds of Upkeep and Started elsewhere over a fake API.

import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "./test/fakeApi";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

async function started() {
  vi.resetModules();
  const api = vi.mocked(await import("./api"));
  const fake = controlsOf(api);
  fake.reset();
  const lines = await import("./queuelines");
  lines.reset();
  lines.start();
  const nav = await import("./queuenav");
  nav.reset();
  return { fake, lines, nav };
}

describe("the Queue's sections", () => {
  it("steps to the section before or after, held at both ends", async () => {
    const { nav } = await started();
    const all = ["summary", "now", "files", "failed"] as const;
    expect(nav.stepped(-1, all)).toBe("summary");
    expect(nav.stepped(1, all)).toBe("now");
    nav.goTo("failed");
    expect(nav.wanted.value).toBe("failed");
    expect(nav.stepped(1, all)).toBe("failed");
    expect(nav.stepped(-1, all)).toBe("files");
  });

  it("takes the last section whose top is at the page's top, the first when none is", async () => {
    const { nav } = await started();
    expect(nav.atTop([])).toBeNull();
    expect(
      nav.atTop([
        { section: "summary", top: 40 },
        { section: "now", top: 300 },
      ]),
    ).toBe("summary");
    expect(
      nav.atTop([
        { section: "summary", top: -500 },
        { section: "now", top: -20 },
        { section: "files", top: 10 },
        { section: "models", top: 400 },
      ]),
    ).toBe("files");
  });

  it("follows the left column once scrolled past its first section, whatever stands beside it", async () => {
    const { nav } = await started();
    const at = (scrolled: number): ReturnType<typeof nav.atTop> =>
      nav.atTop([
        { section: "activity", top: -scrolled },
        { section: "processed", top: 400 - scrolled },
        { section: "worker", top: 800 - scrolled },
        { section: "failed", top: -scrolled },
      ]);
    expect(at(0)).toBe("activity");
    expect(at(400)).toBe("processed");
    expect(at(800)).toBe("worker");
  });

  it("folds Upkeep while it is up to date, opens it on the owner's word, and always while a kind works", async () => {
    const { fake, lines, nav } = await started();
    fake.lines(2, [{ kind: "thumbnail" }, { kind: "search", lastMs: 9 }, { kind: "prune", lastMs: 3 }]);
    await vi.waitFor(() => expect(lines.groups().map((g) => g.id)).toContain("upkeep"));
    const upkeep = (): import("./queuelines").Group => {
      const g = lines.groups().find((x) => x.id === "upkeep");
      if (!g) throw new Error("no upkeep");
      return g;
    };
    const elsewhere = lines.groups().find((g) => g.id === "elsewhere");
    expect(elsewhere && nav.quiet(elsewhere)).toBe(true);
    expect(nav.isOpen(upkeep())).toBe(false);
    nav.fold("upkeep", true);
    expect(nav.isOpen(upkeep())).toBe(true);
    nav.fold("upkeep", false);
    fake.lines(3, [{ kind: "thumbnail" }, { kind: "search", state: "working" }, { kind: "prune", lastMs: 3 }]);
    await vi.waitFor(() => expect(nav.isOpen(upkeep())).toBe(true));
    expect(nav.quiet(upkeep())).toBe(false);
    expect(nav.sections()).toEqual([
      "summary",
      "now",
      "files",
      "upkeep",
      "elsewhere",
      "activity",
      "processed",
      "worker",
      "failed",
    ]);
    nav.stacked.value = true;
    expect(nav.sections().slice(-4)).toEqual(["failed", "activity", "processed", "worker"]);
  });

  it("marks a kind's row with its failures first, else its state", async () => {
    const { fake, lines, nav } = await started();
    fake.lines(2, [
      { kind: "thumbnail", state: "working", failed: 2 },
      { kind: "palette", state: "held" },
    ]);
    await vi.waitFor(() => expect(lines.groups()[0]?.lines.length).toBe(2));
    const files = lines.groups()[0];
    if (!files) throw new Error("no group");
    expect(nav.markOf(files, "ready")).toEqual({ failed: 2, state: "held" });
  });

  it("with Only what needs you, keeps the cards that failed, wait or ask, and the parts with something to say", async () => {
    const { fake, lines, nav } = await started();
    fake.lines(2, [
      { kind: "thumbnail", state: "working" },
      { kind: "palette", state: "held" },
      { kind: "hash", state: "idle", failed: 3 },
      { kind: "search", state: "idle" },
      { kind: "transfer", state: "working", reason: "asking" },
    ]);
    await vi.waitFor(() => expect(lines.groups().length).toBeGreaterThan(1));
    expect(nav.sections("ready")).toContain("now");
    nav.onlyNeeds.value = true;
    const shown = nav.shownGroups("ready");
    expect(shown.map((g) => g.id)).toEqual(["files", "elsewhere"]);
    expect(shown[0]?.lines.map((l) => l.kind)).toEqual(["palette", "hash"]);
    expect(nav.sections("ready")).toEqual(["summary", "files", "elsewhere", "failed"]);
    expect(nav.sections("failed")).toEqual(["summary", "files", "elsewhere", "worker", "failed"]);
    nav.reset();
    expect(nav.onlyNeeds.value).toBe(false);
  });

  it("with Only what needs you and nothing waiting, shows no kind of work", async () => {
    const { fake, lines, nav } = await started();
    fake.lines(2, [
      { kind: "thumbnail", state: "working" },
      { kind: "search", state: "idle" },
    ]);
    await vi.waitFor(() => expect(lines.groups().length).toBeGreaterThan(0));
    nav.onlyNeeds.value = true;
    expect(nav.shownGroups("ready")).toEqual([]);
    expect(nav.sections("ready")).toEqual(["summary"]);
  });
});
