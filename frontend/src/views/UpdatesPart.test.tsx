// Settings › Updates (board 120): what the row offers in each state.

import { fireEvent, render, screen } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "../api";
import { updateStatusOf } from "../test/fakeApi";
import * as up from "../updates";
import { UpdatesPart } from "./UpdatesPart";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const found = {
  version: "1.1.0",
  name: "",
  notes: "",
  pageUrl: "https://example.invalid",
  publishedMs: 0,
  size: 48,
  file: "setup-1.1.0.exe",
};

type Status = Parameters<typeof updateStatusOf>[0];

/** The part drawn with a status. */
function drawn(status: Status): void {
  up.status.value = updateStatusOf(status);
  render(<UpdatesPart />);
}

/** The words of the buttons that can be pressed. */
const buttons = (): (string | null)[] =>
  screen
    .getAllByRole<HTMLButtonElement>("button")
    .filter((b) => !b.disabled && b.getAttribute("aria-disabled") !== "true")
    .map((b) => b.textContent);

const download = (over: Partial<api.UpdateStatus["download"]>): api.UpdateStatus["download"] => ({
  ...updateStatusOf().download,
  ...over,
});

describe("UpdatesPart", () => {
  beforeEach(() => {
    up.status.value = null;
    up.dialog.value = null;
    up.lastFailed.value = null;
  });

  it("offers nothing while updates are off in the build", () => {
    drawn({});
    expect(buttons()).toEqual([]);
    expect(screen.queryByRole("radio")).toBeNull();
  });

  it("checks when asked, and looks once a day when set to", async () => {
    drawn({ on: true });
    fireEvent.click(screen.getByRole("button", { name: "Check for updates" }));
    await vi.waitFor(() => expect(api.checkForUpdates).toHaveBeenCalled());
    fireEvent.click(screen.getByRole("radio", { name: "Once a day" }));
    await vi.waitFor(() => expect(api.setUpdateEvery).toHaveBeenCalledWith("day"));
  });

  it("offers a found version", () => {
    drawn({ on: true, found });
    expect(buttons()).toHaveLength(2);
    fireEvent.click(screen.getByRole("button", { name: /1\.1\.0/ }));
    expect(up.dialog.value).toBe("found");
  });

  it("sends a portable copy to the page: it is replaced by hand", async () => {
    drawn({ on: true, found, portable: true });
    expect(screen.queryByRole("button", { name: /1\.1\.0/ })).toBeNull();
    fireEvent.click(screen.getAllByRole("button")[0] ?? document.body);
    await vi.waitFor(() => expect(api.openReleasePage).toHaveBeenCalled());
  });

  it("offers a skipped version back", async () => {
    drawn({ on: true, found, skipped: "1.1.0" });
    fireEvent.click(screen.getByRole("button", { name: /1\.1\.0/ }));
    await vi.waitFor(() => expect(api.unskipUpdate).toHaveBeenCalled());
    expect(up.dialog.value).toBeNull();
  });

  it("opens the restart once the download is ready", () => {
    drawn({ on: true, found, download: download({ state: "ready" }) });
    fireEvent.click(screen.getAllByRole("button")[0] ?? document.body);
    expect(up.dialog.value).toBe("ready");
  });

  it("shows both sums of a download that failed its check", () => {
    drawn({
      on: true,
      found,
      download: download({ state: "failed", failed: "check_failed", expected: "aa11", got: "bb22" }),
    });
    expect(document.body.textContent).toContain("setup-1.1.0.exe");
    expect(document.body.textContent).toContain("aa11");
    expect(document.body.textContent).toContain("bb22");
  });

  it("names the install that did not finish only in the version it left", () => {
    up.lastFailed.value = { from: "0.1.0", to: "1.1.0", reason: "app_open" };
    drawn({ on: true, version: "0.1.0" });
    expect(document.body.textContent).toContain(up.failedInstallText({ from: "0.1.0", reason: "app_open" }));
  });
});
