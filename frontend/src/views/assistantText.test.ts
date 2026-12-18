import { describe, expect, it } from "vitest";
import type { AssistantCall } from "../api";
import { resultText } from "./assistantText";

const call = (tool: string, files: number, values: Record<string, string>): AssistantCall =>
  ({ atMs: 0, client: "Claude Code", tool, files, result: "ok", values }) as AssistantCall;

describe("the result of a call", () => {
  it("counts the collections listed, and names the collection files were put in", () => {
    expect(resultText(call("list_collections", 0, { count: "3" }))).toBe("Sent 3 collections");
    expect(resultText(call("add_to_collection", 2, { collection: "Coats", count: "2" }))).toBe("Put 2 files in Coats");
  });
});
