// The toast's line: a toast without Undo waits behind one with it (UX review M1).

import { beforeEach, describe, expect, it } from "vitest";
import type { Step } from "./api";
import { dismiss, notice, say } from "./notice";

const step: Step = {
  id: 7,
  action: "file.delete",
  args: {},
  files: 3,
  state: "done",
  undoable: true,
  reason: "",
  createdMs: 0,
  undoneMs: 0,
  hasResult: false,
};

beforeEach(() => {
  while (notice.value) dismiss();
});

describe("the toast", () => {
  it("replaces a toast without Undo", () => {
    say({ kind: "thumbsRemade" });
    say({ kind: "libraryAdded" });
    expect(notice.value?.kind).toBe("libraryAdded");
  });

  it("keeps a toast with Undo up: another waits until it goes, then comes up", () => {
    say({ kind: "deleted", count: 3 });
    say({ kind: "libraryAdded" });
    expect(notice.value?.kind).toBe("deleted");
    dismiss();
    expect(notice.value?.kind).toBe("libraryAdded");
    dismiss();
    expect(notice.value).toBeNull();
  });

  it("lets undo's own toast and a newer Undo replace it", () => {
    say({ kind: "deleted", count: 3 });
    say({ kind: "undone", step });
    expect(notice.value?.kind).toBe("undone");
    say({ kind: "step", step });
    say({ kind: "deleted", count: 1 });
    expect(notice.value).toEqual({ kind: "deleted", count: 1 });
  });
});
