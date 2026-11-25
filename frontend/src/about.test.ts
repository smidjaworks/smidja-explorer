// The rows of "About and diagnostics" and the text "Copy details" makes.

import { describe, expect, it, vi } from "vitest";
import { detailsText, duration, problemLine, sections } from "./about";
import { diagnosticsOf } from "./test/fakeApi";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const NOW = Date.UTC(2026, 10, 25, 12);

describe("about", () => {
  it("writes a span of time in hours and minutes", () => {
    expect(duration(14 * 60_000)).toBe("14 min");
    expect(duration((3 * 60 + 14) * 60_000)).toBe("3 h 14 min");
    expect(duration(-5)).toBe("0 min");
  });

  it("says what is not known rather than leaving it empty", () => {
    const d = diagnosticsOf({
      app: { ...diagnosticsOf().app, windows: "", webView: "", builtMs: 0 },
      worker: { state: "starting", version: "", protocol: 1, restarts: 0, formats: [], stop: "" },
      data: { path: "D:\\data", files: [], freeBytes: -1, copyMs: 0 },
    });
    const [app, worker, data] = sections(d, NOW);
    expect(app?.rows.map((r) => r.value).slice(0, 4)).toEqual(["0.1.0", "7", "Unknown", "Unknown"]);
    expect(worker?.rows.map((r) => r.value)).toEqual(["Starting", "Unknown", "0", "Unknown", "None"]);
    expect(worker?.rows[0]?.tone).toBe("warn");
    expect(data?.rows.map((r) => r.value)).toEqual(["D:\\data", "Unknown", "None yet"]);
  });

  it("names the library folders that cannot be read, and marks failed jobs", () => {
    const d = diagnosticsOf({
      library: { folders: 3, connected: 1, files: 10, missing: 0, jobsWaiting: 0, jobsFailed: 0 },
    });
    const library = sections(d, NOW)[3];
    expect(library?.rows[0]?.value).toBe("3, 1 connected");
    expect(library?.rows[4]?.tone).toBeUndefined();
    expect(sections(diagnosticsOf(), NOW)[3]?.rows[4]?.tone).toBe("danger");
  });

  it("words a problem by its kind and code, with a fallback for an unknown code", () => {
    expect(problemLine({ atMs: NOW, kind: "worker", code: "hung", subject: "" })[2]).toBe(
      "The worker took too long over a file and was stopped",
    );
    expect(problemLine({ atMs: NOW, kind: "thumbnail", code: "new_code", subject: "C:\\a\\b.png" })[2]).toBe(
      "b.png: a problem the log describes (new_code)",
    );
  });

  it("copies every section and every problem", () => {
    const text = detailsText(diagnosticsOf(), NOW);
    expect(text.split("\n").slice(0, 3)).toEqual(["About and diagnostics", "", "App"]);
    expect(text).toContain("Database format: 7\n");
    expect(text).toContain("Image decoders: JPEG, PNG\n");
    expect(text).toContain("Thumbnail  scan_0412.psd: this kind of file has no preview\n");
    expect(detailsText(diagnosticsOf({ problems: [] }), NOW)).toContain(
      "Recent problems\nNo problems since the app started.\n",
    );
  });
});
