// The photo tagger's rule on library folders (board 48) over a fake API:
// the nearest folder's rule counts, the menu ticks the rule in force, a
// change says what it did in an undoable toast.

import { describe, expect, it, vi } from "vitest";
import type { RoleRule } from "./api";
import { freshApi } from "./test/app";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const rule = (dir: number, path: string, mode: "always" | "never"): RoleRule => ({
  dir,
  path,
  role: "tagger:image:photo",
  mode,
});

const rules = [rule(5, "C:\\Refs\\cosplay", "always"), rule(6, "C:\\Refs\\scans", "never")];

describe("the photo rules", () => {
  it("counts the nearest folder's rule, in any case, and none above the library's", async () => {
    await freshApi();
    const photo = await import("./photorules");
    expect(photo.ruleInForce("C:\\Refs\\cosplay\\2024", rules)?.dir).toBe(5);
    expect(photo.ruleInForce("c:\\refs\\SCANS", rules)?.mode).toBe("never");
    expect(photo.ruleInForce("C:\\Refs\\cosplayers", rules)).toBeUndefined(); // a name that only begins alike
    expect(photo.ruleInForce("C:\\Refs", rules)).toBeUndefined();
    const nested = [...rules, rule(7, "C:\\Refs\\cosplay\\scans", "never")];
    expect(photo.ruleInForce("C:\\Refs\\cosplay\\scans\\a", nested)?.dir).toBe(7);
  });

  it("ticks the mode the folders share, else as found", async () => {
    await freshApi();
    const photo = await import("./photorules");
    expect(photo.modeOf(["C:\\Refs\\cosplay", "C:\\Refs\\cosplay\\x"], rules)).toBe("always");
    expect(photo.modeOf(["C:\\Refs\\cosplay", "C:\\Refs\\scans"], rules)).toBe("");
    expect(photo.modeOf(["C:\\Refs"], rules)).toBe("");
    expect(photo.ownRule(6, rules)?.mode).toBe("never");
    expect(photo.folderName("C:\\Refs\\cosplay\\")).toBe("cosplay");
  });

  it("sets a rule, says what it made due in a toast with Undo, and reads the rules again", async () => {
    const { api, fake } = await freshApi();
    fake.models().paths.set(5, "C:\\Refs\\cosplay");
    fake.models().change = { due: 1204, dropped: 0 };
    const photo = await import("./photorules");
    const notice = await import("./notice");
    await photo.set({ dirs: [5], name: "cosplay" }, "always");
    expect(api.setRoleRule).toHaveBeenCalledWith([5], "tagger:image:photo", "always");
    expect(notice.notice.value).toEqual({
      kind: "photoRule",
      mode: "always",
      name: "cosplay",
      folders: 1,
      due: 1204,
      dropped: 0,
    });
    expect(photo.rules.value.map((r) => r.mode)).toEqual(["always"]);
    await photo.set({ dirs: [5], name: "cosplay" }, "");
    expect(photo.rules.value).toEqual([]);
  });
});
