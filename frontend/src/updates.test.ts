// The Updates row in words, and what the found and ready states offer (board 120).

import { describe, expect, it, vi } from "vitest";
import { updateStatusOf } from "./test/fakeApi";
import { downloadFailedText, failedInstallText, failedText, offered, rowText } from "./updates";
import { t } from "./i18n";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const NOW = new Date(2026, 11, 4, 12).getTime();
const found = {
  version: "1.1.0",
  name: "",
  notes: "",
  pageUrl: "https://example.invalid",
  publishedMs: 0,
  size: 48,
  file: "x",
};

describe("updates", () => {
  it("says updates are off while the build names no address", () => {
    expect(rowText(updateStatusOf(), NOW)).toBe("Updates are off in this build: it names no place to look for them.");
  });

  it("says when it last checked, and what it found", () => {
    const on = updateStatusOf({ on: true, checkedMs: new Date(2026, 11, 4, 9, 12).getTime() });
    expect(rowText(on, NOW)).toMatch(/^Checked today at .*: this is the newest version\.$/);
    expect(rowText(updateStatusOf({ on: true }), NOW)).toBe("Not checked yet.");
    expect(rowText({ ...on, found }, NOW)).toBe("Version 1.1.0 is available.");
    expect(rowText({ ...on, found, skipped: "1.1.0" }, NOW)).toBe(
      "You skipped 1.1.0. A newer version will be offered.",
    );
    expect(rowText({ ...on, found, portable: true }, NOW)).toMatch(/replace it by hand/);
  });

  it("offers a found version only when it is not skipped or downloading", () => {
    const st = updateStatusOf({ on: true, found });
    expect(offered(st)).toBe(true);
    expect(offered({ ...st, skipped: "1.1.0" })).toBe(false);
    expect(offered({ ...st, download: { ...st.download, state: "downloading" } })).toBe(false);
  });

  it("says why a check or a download failed", () => {
    expect(failedText(updateStatusOf({ failed: "unreachable" }))).toBe(
      "GitHub could not be reached. Check the connection, or try again later.",
    );
    expect(failedText(updateStatusOf())).toBe("");
    const st = updateStatusOf({ found });
    const failed = (f: string) => ({
      ...st,
      download: { ...st.download, state: "failed", failed: f, drive: "C:", need: 48 },
    });
    expect(downloadFailedText(failed("no_room"))).toMatch(/^There is not enough room on C: for the download/);
    expect(downloadFailedText(failed("check_failed"))).toBe(
      "The download of 1.1.0 did not pass its check, so it was not installed.",
    );
  });
});

describe("failedInstallText", () => {
  it("names the installer's reason, else points to the log", () => {
    expect(failedInstallText({ from: "0.1.0", reason: "app_open" })).toBe(
      t("updates.failedInstall.appOpen", { version: "0.1.0" }),
    );
    expect(failedInstallText({ from: "0.1.0", reason: "" })).toBe(
      t("updates.failedInstall.body", { version: "0.1.0" }),
    );
  });
});
