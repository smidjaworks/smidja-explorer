// The graphics card's part of Settings › Background work (board 7) over a
// fake API: the rules stored with the rest, the program list, the hours
// typed, and the card's memory.

import { describe, expect, it, vi } from "vitest";
import { startedApp } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the models' rules", () => {
  it("has the defaults until stored, and stores a change with the other settings", async () => {
    const { api } = await startedApp();
    const bg = await import("./bgrules");
    expect(bg.rules()).toEqual({ gpu: true, mode: "auto", from: 1, to: 7, programs: [] });
    await bg.setRules({ mode: "scheduled", from: 22 });
    expect(api.saveSettings).toHaveBeenLastCalledWith(
      expect.objectContaining({ pauseGpu: true, backgroundMode: "scheduled", backgroundFrom: 22, backgroundTo: 7 }),
    );
    expect(bg.rules().mode).toBe("scheduled");
  });

  it("adds a program once, whatever its case or .exe, and takes it off", async () => {
    await startedApp();
    const bg = await import("./bgrules");
    expect(bg.withProgram(["blender.exe"], " Blender ")).toEqual(["blender.exe"]);
    expect(bg.withProgram(["blender.exe"], "obs64.exe")).toEqual(["blender.exe", "obs64.exe"]);
    await bg.addProgram("blender.exe");
    await bg.addProgram("BLENDER");
    expect(bg.rules().programs).toEqual(["blender.exe"]);
    await bg.loadRunning();
    expect(bg.running.value).toEqual(["Photoshop.exe", "chrome.exe"]); // the listed one is not offered again
    await bg.removeProgram("blender.exe");
    expect(bg.rules().programs).toEqual([]);
  });

  it("reads an hour typed, and says why another is not one", async () => {
    await startedApp();
    const bg = await import("./bgrules");
    expect(bg.parseHour("1")).toEqual({ hour: 1 });
    expect(bg.parseHour(" 07:00 ")).toEqual({ hour: 7 });
    expect(bg.parseHour("23.00")).toEqual({ hour: 23 });
    expect(bg.parseHour("7:30")).toEqual({ problem: "whole" });
    expect(bg.parseHour("24:00")).toEqual({ problem: "format" });
    expect(bg.parseHour("seven")).toEqual({ problem: "format" });
  });

  it("gives the card's memory in GB, or nothing when it is not known", async () => {
    await startedApp();
    const bg = await import("./bgrules");
    const r = { readable: true, source: "nvml", othersPct: 34, othersEncPct: 0, memFreeMb: 2150, memTotalMb: 12288 };
    expect(bg.memory(r)).toEqual({ used: 9.9, total: 12, free: 2.1 });
    expect(bg.memory({ ...r, memTotalMb: -1 })).toBeNull();
  });
});
