// Installed's rows (board 224): every state that needs the owner shows its
// one Status, as Settings counts them; on, off and all off show none.

import { describe, expect, it } from "vitest";
import type { Extension } from "../api";
import { attentionCount } from "../extensionstate";
import { extensionFixture } from "../test/fakeExtensions";
import { rowState } from "./installedText";

describe("a row's Status", () => {
  it.each<[string, Partial<Extension>]>([
    ["other_extension", { reach: "other_extension" }],
    ["needs_newer_app", { reach: "needs_newer_app" }],
    ["too_old", { reach: "too_old" }],
    ["not_ready", { reach: "not_ready" }],
    ["not_reachable", { reach: "not_reachable" }],
  ])("warns of %s, which Settings counts", (_, over) => {
    const e = extensionFixture(over);
    expect(attentionCount([e], true)).toBe(1);
    const shown = rowState(e, true, "");
    expect(shown.state).toBe("below");
    expect(shown.label).not.toBe("");
  });

  it("shows none while it is on, off or all are off", () => {
    const none = { state: "none", label: "" };
    expect(rowState(extensionFixture(), true, "")).toEqual(none);
    expect(rowState(extensionFixture({ on: false }), true, "")).toEqual(none);
    expect(rowState(extensionFixture({ reach: "too_old" }), false, "")).toEqual(none);
  });
});
