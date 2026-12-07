// The views write layout only: they never call Go. They may take from
// ../api its types, its constants (reason codes, kinds, orders) and the few
// pure helpers named below; every call to Go goes through a state module.
// The test reads the views as text and checks each name they take from
// ../api against what the real module exports: a function is a call,
// unless it is one of the pure helpers.

import { describe, expect, it } from "vitest";

/** The views of src/views, by path, as text; the tests left out. */
const views: Readonly<Record<string, string>> = import.meta.glob<string>(
  ["./*.ts", "./*.tsx", "!./*.test.ts", "!./*.test.tsx"],
  { query: "?raw", import: "default", eager: true },
);

/** The functions of ../api that call nothing: they build a value from their arguments. */
const pure = new Set(["metadataReasonOf", "outsidePictureUrl"]);

/** A value import of ../api: `import * as name` or `import { a, type B }`, with `import type` left out. */
const importOf = /^import (?!type )(\* as (\w+)|\{([^}]*)\}) from "\.\.\/api";$/gm;

/** The names a view takes from ../api as values. */
function namesTaken(text: string): string[] {
  const out: string[] = [];
  for (const m of text.matchAll(importOf)) {
    const whole = m[2];
    if (whole !== undefined) {
      for (const use of text.matchAll(new RegExp(`\\b${whole}\\.(\\w+)`, "g"))) out.push(use[1] ?? "");
      continue;
    }
    for (const part of (m[3] ?? "").split(",")) {
      const name = part.trim();
      if (name !== "" && !name.startsWith("type ")) out.push(name.split(/\s+as\s+/)[0] ?? name);
    }
  }
  return out;
}

describe("the views", () => {
  it("never call Go through ../api", async () => {
    const api: Readonly<Record<string, unknown>> = await import("../api");
    const calls: string[] = [];
    for (const [path, text] of Object.entries(views)) {
      for (const name of namesTaken(text)) {
        if (typeof api[name] === "function" && !pure.has(name)) calls.push(`${path}: ${name}`);
      }
    }
    expect(Object.keys(views).length).toBeGreaterThan(100);
    expect(calls).toEqual([]);
  });

  it("are read by the test: a call taken from ../api is found", () => {
    expect(namesTaken('import * as api from "../api";\napi.openFolder(1); const r: api.FileRow;')).toEqual([
      "openFolder",
      "FileRow",
    ]);
    expect(namesTaken('import { REASON_X, type Batch, listBatches as list } from "../api";')).toEqual([
      "REASON_X",
      "listBatches",
    ]);
    expect(namesTaken('import type * as api from "../api";\napi.openFolder(1);')).toEqual([]);
  });
});
