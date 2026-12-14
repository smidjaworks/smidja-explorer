// The section "About and diagnostics" of the settings, over a fake API: the
// four sections and the recent problems from what Go reports, Copy details
// and Open the log folder.

import { act, fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";
import { diagnosticsOf, metricRowOf, metricsOf } from "../test/fakeApi";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The settings open on "About and diagnostics". */
async function opened() {
  const { api } = await startedApp();
  await openSettingsAt("About and diagnostics");
  await screen.findByText("Database format");
  return { api };
}

describe("Settings, about and diagnostics", () => {
  it("shows the sections from what Go reports", async () => {
    await opened();
    const page = within(document.querySelector<HTMLElement>(".settings__content")!);
    for (const title of ["App", "Worker", "Data", "Library", "Recent problems"]) {
      expect(page.getByRole("heading", { name: title })).toBeTruthy();
    }
    expect(screen.getByText(/^0\.1\.0, built /)).toBeTruthy();
    expect(screen.getByText("11, build 26200")).toBeTruthy();
    expect(screen.getByText("131.0.2903.70")).toBeTruthy();
    expect(screen.getByText("JPEG, PNG")).toBeTruthy();
    expect(screen.getByText("2, all connected")).toBeTruthy();
    expect(screen.getByText("154,246")).toBeTruthy();
    expect(screen.getByText(/^library\.db, 412 MB$/)).toBeTruthy();
    const problems = screen.getByRole("table", { name: "Recent problems" });
    const heads = within(problems).getAllByRole("columnheader");
    expect(heads.map((h) => h.textContent)).toEqual(["When", "Kind", "What happened"]);
    expect(within(problems).queryAllByRole("button")).toHaveLength(0); // nothing sorts
    expect(within(problems).getByText("scan_0412.psd: this kind of file has no preview")).toBeTruthy();
    expect(within(problems).getByText(/^E:\\backup: the folder cannot be read/)).toBeTruthy();
  });

  it("copies the details as text, with the version", async () => {
    const { api } = await opened();
    fireEvent.click(screen.getByRole("button", { name: "Copy details" }));
    await vi.waitFor(() => expect(api.copyText).toHaveBeenCalled());
    const text = api.copyText.mock.calls[0]?.[0] ?? "";
    expect(text).toMatch(/^About and diagnostics\n/);
    expect(text).toContain("Version: 0.1.0, built ");
    expect(text).toContain("Jobs failed: 3");
    expect(text).toContain("Folder scan  E:\\backup: the folder cannot be read");
    expect(text).toMatch(/\nMeasured on this computer \(since .+, read .+\)\nNothing measured yet\n/);
  });

  it("shows what was measured on this computer, nothing measured yet at the start", async () => {
    await opened();
    expect(screen.getByRole("heading", { name: "Measured on this computer" })).toBeTruthy();
    expect(screen.getByText("Nothing measured yet")).toBeTruthy();
    expect(screen.getByText(/These figures stay on this computer: nothing is sent/)).toBeTruthy();
  });

  it("reads the figures again on Refresh, and draws a table for each part", async () => {
    const { api } = await opened();
    api.metrics.mockResolvedValueOnce(
      metricsOf({
        worker: [metricRowOf({ name: "thumbnail", count: 12, p50Ms: 14, p95Ms: 38, series: [12, 14] })],
        stores: [metricRowOf({ name: "library", count: 48, p50Ms: 0.4, p95Ms: 412, slow: 3, series: [4, 8] })],
      }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Refresh" }));
    const worker = await screen.findByRole("table", { name: "The worker" });
    expect(within(worker).getByText("Thumbnail")).toBeTruthy();
    expect(within(worker).getByRole("img", { name: /^Thumbnail: 12 ms to 14 ms since / })).toBeTruthy();
    const stores = screen.getByRole("table", { name: "The databases" });
    expect(within(stores).getByText("412 ms, over 250 ms")).toBeTruthy();
    expect(screen.getByRole("table", { name: "The app's memory and threads" })).toBeTruthy();
    expect(screen.getByRole("table", { name: "Background work and thumbnails" })).toBeTruthy();
  });

  it("checks the library on request in Backup and transfer, and shows how far, then the result", async () => {
    const { api } = await startedApp();
    await openSettingsAt("Backup and transfer");
    await screen.findByText("No problems");
    expect(screen.getByText(/^Quick check /)).toBeTruthy();
    const base = await api.libraryHealth();
    api.libraryHealth.mockResolvedValueOnce({ ...base, running: true, done: 1, total: 4 });
    api.libraryHealth.mockResolvedValue({ ...base, checkKind: "full" });
    vi.useFakeTimers({ shouldAdvanceTime: true });
    fireEvent.click(screen.getByRole("button", { name: "Check now" }));
    await vi.waitFor(() => expect(api.checkLibrary).toHaveBeenCalled());
    await screen.findByText("Checking library.db · 25%");
    const { CHECK_POLL_MS } = await import("../integrity");
    await act(async () => {
      await vi.advanceTimersByTimeAsync(CHECK_POLL_MS);
    });
    await screen.findByText(/^Full check /);
    expect(screen.queryByText(/^Checking library\.db/)).toBeNull();
  });

  it("opens the log folder", async () => {
    const { api } = await opened();
    fireEvent.click(screen.getByRole("button", { name: "Open the log folder" }));
    await vi.waitFor(() => expect(api.showLog).toHaveBeenCalled());
  });

  it("says when there were no problems", async () => {
    const { api } = await startedApp();
    api.diagnostics.mockResolvedValueOnce(diagnosticsOf({ problems: [] }));
    const set = await import("../settings");
    const { Settings } = await import("./Settings");
    set.show();
    render(<Settings />);
    fireEvent.click(await screen.findByRole("button", { name: "About and diagnostics" }));
    await screen.findByText("No problems since the app started.");
    expect(within(screen.getByRole("table", { name: "Recent problems" })).getAllByRole("columnheader")).toHaveLength(3);
  });
});
