import { describe, expect, it } from "vitest";
import type { ExtensionCall } from "../api";
import { extensionFixture } from "../test/fakeExtensions";
import { failureText } from "../extensionstate";
import { callResult, newPermissionSummary, permissionSummary } from "./extensionText";

const names = (n: number, from = 0): string[] => Array.from({ length: n }, (_, i) => `x.p${from + i}`);

describe("a failure in words", () => {
  it("says a kind the catalogue lacks as the other failure, never raw, with the tool's code", () => {
    expect(failureText("timed_out", "")).toBe("Timed out");
    expect(failureText("brand_new", "")).toBe("It did not answer as expected");
    expect(failureText("error", "E42")).toBe("Error: E42");
  });

  it("reads the call log's result as a kind, or as the tool's code of an error", () => {
    const call = (result: string): ExtensionCall => ({
      atMs: 0,
      hook: "",
      call: "",
      files: 0,
      result,
      ms: 0,
      sent: 0,
      got: 0,
    });
    expect(callResult(call("timed_out"))).toBe("Timed out");
    expect(callResult(call("denied"))).toBe("Error: denied");
  });
});

describe("the summary over a long list", () => {
  it("counts what the groups show, the asked and what is asked beyond them, with the new ones", () => {
    const e = extensionFixture({ asked: names(10), asksMore: names(4, 10), granted: [] });
    expect(permissionSummary(e, []).summary).toBe(
      "Asked: 14. New: 4. May change your library: 0. Off until you tick them: 14.",
    );
    expect(permissionSummary(extensionFixture({ asked: names(12) }), []).summary).toBeUndefined();
  });

  it("is over an update's long list of new permissions too", () => {
    expect(newPermissionSummary(names(13), names(3)).summary).toBe(
      "Asked: 13. New: 13. May change your library: 0. Off until you tick them: 10.",
    );
  });
});
