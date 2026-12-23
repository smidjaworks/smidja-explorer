// Files it draws (board 249) on an extension's page and in Remove, and the
// reads of its counts: one at a time, the next a moment later.

import { fireEvent, screen, within } from "@testing-library/preact";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { ExtensionFormat } from "../api";
import { controlsOf } from "../test/fakeApi";
import { openExtensionsTab, startedApp } from "../test/app";
import { extensionFixture } from "../test/fakeExtensions";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const format = (over: Partial<ExtensionFormat>): ExtensionFormat => ({
  format: ".vox",
  refused: "",
  takenBy: "",
  files: 0,
  made: 0,
  none: 0,
  ...over,
});

const ROWS = [
  format({ format: ".psd", refused: "built-in" }),
  format({ files: 1204, made: 1198, none: 6 }),
  format({ format: ".qb", files: 38, made: 31 }),
  format({ format: ".obj", refused: "taken", takenBy: "models" }),
];

async function page(over: Parameters<typeof extensionFixture>[0], rows = ROWS) {
  const { api } = await startedApp();
  api.extensionFormats.mockResolvedValue(rows);
  controlsOf(api).extensions([
    extensionFixture({ granted: ["file.facts", "file.path"], formats: rows.map((r) => r.format), ...over }),
    extensionFixture({ id: "models", name: { en: "Model viewer" } }),
  ]);
  await import("../extensions");
  (await import("../live")).partOf("extensions")?.listen?.();
  await openExtensionsTab("installed");
  fireEvent.click(await screen.findByText("Dead links"));
  await screen.findByText("Which files");
  return api;
}

const rowTexts = async (): Promise<string[]> => {
  const table = await screen.findByRole("table", { name: "The formats Dead links draws" });
  return within(table)
    .getAllByRole("row")
    .slice(1)
    .map((r) => r.textContent ?? "");
};

afterEach(() => vi.useRealTimers());

describe("the files an extension draws, on its page", () => {
  it("is not shown for an extension that draws none", async () => {
    const api = await page({ formats: [] });
    expect(screen.queryByText("Files it draws")).toBeNull();
    expect(api.extensionFormats).not.toHaveBeenCalled();
  });

  it("says how far each format is, those not given last with why", async () => {
    await page({});
    const rows = await rowTexts();
    expect(rows[0]).toMatch(
      /^\.vox1,2041198 made.*6 files hold no picture|^\.vox1,2041,198 made.*6 files hold no picture/,
    );
    expect(rows[1]).toMatch(/^\.qb3831 made.*7 to go/);
    expect(rows[2]).toMatch(/^\.psd—Not given.*the app reads this format itself/);
    expect(rows[3]).toMatch(/^\.obj—Not given.*Model viewer draws it already/);
  });

  it("says that all is done, and while it is off that new files wait", async () => {
    await page({}, [format({ files: 38, made: 38 })]);
    expect(await screen.findByText("Every file has its answer.")).toBeTruthy();
    expect((await rowTexts())[0]).toMatch(/All made/);
    fireEvent.click(screen.getByRole("switch", { name: "On" }));
    expect(await screen.findByText(/^Switched off: the pictures stay/)).toBeTruthy();
  });

  it("asks for the path on disk without it, and gives it at a press", async () => {
    const api = await page({ granted: ["file.facts"] }, [format({}), format({ format: ".qb" })]);
    expect(await screen.findByText(/It draws \.vox and \.qb files, and needs their path on disk/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Allow" }));
    await vi.waitFor(() =>
      expect(api.grantExtension).toHaveBeenCalledWith("dead-links", expect.arrayContaining(["file.path"])),
    );
    expect(await rowTexts()).toHaveLength(2);
  });

  it("says in Remove how many pictures go, and that the tags stay", async () => {
    await page({});
    fireEvent.click(screen.getByRole("button", { name: "Remove…" }));
    const dialog = await screen.findByRole("dialog");
    expect(
      await within(dialog).findByText(
        /^Its 1,?229 pictures are deleted, and \.vox and \.qb files show their icon again\./,
      ),
    ).toBeTruthy();
  });
});

describe("the reads of the counts", () => {
  it("run one at a time, the next a moment later, however often they are asked for", async () => {
    vi.useFakeTimers();
    const api = await import("../api");
    const f = await import("../extensionformats");
    f.reset();
    const read = vi.mocked(api.extensionFormats).mockClear();
    const e = extensionFixture({ formats: [".vox"] });
    for (let i = 0; i < 5; i++) void f.readFormats(e);
    await vi.advanceTimersByTimeAsync(f.READ_EVERY - 1);
    expect(read).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(2);
    expect(read).toHaveBeenCalledTimes(2);
    await vi.advanceTimersByTimeAsync(5 * f.READ_EVERY);
    expect(read).toHaveBeenCalledTimes(2);
  });

  it("do not keep another extension's waiting: its read cuts the wait short", async () => {
    vi.useFakeTimers();
    const api = await import("../api");
    const f = await import("../extensionformats");
    f.reset();
    const read = vi.mocked(api.extensionFormats).mockClear();
    const one = extensionFixture({ id: "one", formats: [".vox"] });
    void f.readFormats(one);
    void f.readFormats(one); // waits its moment
    await vi.advanceTimersByTimeAsync(1);
    void f.readFormats(extensionFixture({ id: "two", formats: [".qb"] }));
    await vi.advanceTimersByTimeAsync(1);
    expect(read.mock.calls.map((c) => c[0])).toEqual(["one", "two"]);
    await vi.advanceTimersByTimeAsync(5 * f.READ_EVERY);
    expect(read).toHaveBeenCalledTimes(2);
  });
});
