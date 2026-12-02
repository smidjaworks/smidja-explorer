// Go's reason codes read once, and each hold and stop said one way.

import { describe, expect, it, vi } from "vitest";
import { heldFor, heldText, holdOf, stopOf, stoppedText, stoppedWhy, waitOf } from "./holds";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

describe("the reasons", () => {
  it("reads a hold, a listed program, and nothing for the short check of the card", () => {
    expect(holdOf("game")).toEqual({ hold: "game", program: "" });
    expect(holdOf("program:blender.exe")).toEqual({ hold: "program", program: "blender.exe" });
    expect(holdOf("gpu_check")).toBeNull();
    expect(holdOf("")).toBeNull();
    expect(holdOf("toString")).toBeNull();
  });

  it("reads a stop and a wait", () => {
    expect(stopOf("disk_full")).toBe("disk_full");
    expect(stopOf("game")).toBeNull();
    expect(waitOf("waits:describe")).toEqual({ wait: "line", line: "describe" });
    expect(waitOf("more_tags")).toEqual({ wait: "more_tags", line: "" });
    expect(waitOf("game")).toBeNull();
  });
});

describe("the words", () => {
  it("says a hold in one sentence, the owner's pause apart", () => {
    expect(heldText("game")).toBe("Held: a full-screen program is in front");
    expect(heldText("program", "blender.exe")).toBe("Held: blender.exe is running");
    expect(heldFor("user_pause")).toBe("Paused by you");
    expect(heldFor("dancing")).toBe("Held");
  });

  it("says a stop, and why a pass stopped", () => {
    expect(stoppedText("disk_full")).toBe("Stopped: the data drive is full");
    expect(stoppedWhy("battery")).toBe("the computer is on battery");
    expect(stoppedWhy("write_failed")).toBe("changes could not be saved");
    expect(stoppedWhy("")).toBeNull();
  });
});
