import { describe, expect, it } from "vitest";
import type { ApiError } from "../api";
import type { PlaceProblem } from "../extensionplace";
import { problemWords } from "./PlaceProblem";

const PRESS = { action: "save", values: {}, key: "save" };
const refused = (reason: string, message = "No."): PlaceProblem => {
  const error: ApiError = { code: "refused", reason, message };
  return { kind: "refused", error, retry: PRESS };
};

describe("a place's problem in words", () => {
  it("says not reachable only when the tool could not be reached, with Try again", () => {
    const w = problemWords(refused("extension_start"), "Rules");
    expect(w.text).toMatch(/^Rules is not reachable\./);
    expect(w.action).toBe("retry");
  });

  it("says another refusal neutrally, with Try again only where it can help", () => {
    const noAction = problemWords(refused("extension_no_action"), "Rules");
    expect(noAction.text).toMatch(/^Rules refused it\./);
    expect(noAction.action).toBeNull();
    expect(problemWords(refused("extension_too_many"), "Rules").action).toBe("retry");
    expect(problemWords(refused("busy"), "Rules").action).toBe("retry");
  });

  it("offers Show again when Go no longer keeps the view", () => {
    const w = problemWords(refused("extension_dialog_gone"), "Rules");
    expect(w).toEqual({ text: "This view is no longer open.", action: "showAgain" });
  });

  it("says a failure in the one wording: the tool's message for an error, with its code", () => {
    const failed: PlaceProblem = { kind: "failed", failure: "error", code: "E42", message: "Disk full", retry: PRESS };
    expect(problemWords(failed, "Rules").text).toBe("Rules could not answer. Disk full: E42.");
  });
});
