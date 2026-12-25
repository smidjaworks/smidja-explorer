// A run of an extension's command (board 195): started from a menu's line
// on what the menu is on, cancelled from the Queue, and what its end says
// and opens.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "./api";
import { load } from "./extensioncommands";
import * as runs from "./extensionruns";
import { partOf } from "./live";
import * as notice from "./notice";
import * as problem from "./problem";
import * as searchfield from "./searchfield";
import * as viewer from "./viewer";
import { controlsOf, rejection } from "./test/fakeApi";
import { commandFixture, ranFixture } from "./test/fakeExtensionRuns";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());
vi.mock("./searchfield", () => ({ typeText: vi.fn(), enter: vi.fn() }));
vi.mock("./viewer", () => ({ openInItsFolder: vi.fn() }));

const fake = controlsOf(api);
const wrote = { added: 2, removed: 0, files: 2, made: [], claims: 0, step: 7 };

beforeEach(async () => {
  fake.reset();
  vi.clearAllMocks();
  notice.dismiss();
  problem.problem.value = null;
  fake.extensionRuns.list(commandFixture());
  partOf("extensionruns")?.listen?.();
  await load();
  vi.mocked(api.extensionCommands).mockClear();
});

afterEach(() => notice.dismiss());

describe("a line of Extensions ›", () => {
  it("runs its command on what the menu is on, and the commands are read again", async () => {
    await runs.runPick("ext:dead-links/check", { files: [3, 4] });
    expect(api.runExtensionCommand).toHaveBeenCalledWith({
      extension: "dead-links",
      command: "check",
      files: [3, 4],
      folder: 0,
      search: "",
    });
    expect(api.extensionCommands).toHaveBeenCalledTimes(1);
    expect(problem.problem.value).toBeNull();
  });

  it("runs nothing when its command is no longer listed", async () => {
    await runs.runPick("ext:dead-links/gone", { folder: 5 });
    expect(api.runExtensionCommand).not.toHaveBeenCalled();
  });

  it("shows a refusal as the window's problem, and reads the commands again", async () => {
    vi.mocked(api.runExtensionCommand).mockRejectedValueOnce(rejection("busy", "extension_command_running"));
    await runs.runPick("ext:dead-links/check", { files: [3] });
    expect(problem.problem.value?.reason).toBe("extension_command_running");
    expect(api.extensionCommands).toHaveBeenCalledTimes(1);
  });
});

describe("Cancel on a run's line", () => {
  it("stops that command, a refusal shown as the window's problem", async () => {
    vi.mocked(api.cancelExtensionCommand).mockRejectedValueOnce(rejection("not_found", "extension_unknown"));
    runs.cancel("dead-links", "check");
    expect(api.cancelExtensionCommand).toHaveBeenCalledWith("dead-links", "check");
    await vi.waitFor(() => expect(problem.problem.value?.reason).toBe("extension_unknown"));
  });
});

describe("the end of a run", () => {
  it("is said with the names of its command and extension, however it ended, and the commands are read again", () => {
    for (const state of ["done", "failed", "cancelled"] as const) {
      const ran = ranFixture({ state, written: wrote });
      fake.extensionRuns.ended(ran);
      expect(notice.notice.value).toEqual({
        kind: "extensionRan",
        ran,
        extension: "Dead links",
        command: "Check links",
      });
    }
    expect(api.extensionCommands).toHaveBeenCalledTimes(3);
  });

  it("is said by the IDs of a command no longer listed", () => {
    fake.extensionRuns.ended(ranFixture({ command: "gone" }));
    expect(notice.notice.value).toMatchObject({ extension: "dead-links", command: "gone" });
  });

  it("opens what the tool asked for only when it is done", () => {
    fake.extensionRuns.ended(ranFixture({ state: "failed", openSearch: "tag:hands", openFile: 8 }));
    fake.extensionRuns.ended(ranFixture({ state: "cancelled", openFile: 8 }));
    expect(searchfield.typeText).not.toHaveBeenCalled();
    expect(viewer.openInItsFolder).not.toHaveBeenCalled();
    fake.extensionRuns.ended(ranFixture({ openSearch: "tag:hands" }));
    expect(searchfield.typeText).toHaveBeenCalledWith("tag:hands");
    expect(searchfield.enter).toHaveBeenCalledTimes(1);
    fake.extensionRuns.ended(ranFixture({ openFile: 8 }));
    expect(viewer.openInItsFolder).toHaveBeenCalledWith(8);
  });

  it("has no toast when its dialog says it all, and one when it also wrote, said or passed over something", () => {
    fake.extensionRuns.ended(ranFixture({ dialog: "r1" }));
    expect(notice.notice.value).toBeNull();
    for (const more of [{ written: wrote }, { toast: "Two checked." }, { failed: 1 }]) {
      notice.dismiss();
      fake.extensionRuns.ended(ranFixture({ dialog: "r1", ...more }));
      expect(notice.notice.value?.kind).toBe("extensionRan");
    }
  });
});
