// The Updates row in words, and what the found and ready states offer (board 120).

import { describe, expect, it, vi } from "vitest";
import * as api from "./api";
import { updateStatusOf } from "./test/fakeApi";
import {
  downloadFailedText,
  failedInstallText,
  failedText,
  offered,
  read,
  refused,
  rowText,
  start,
  status,
} from "./updates";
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
    expect(downloadFailedText(failed("file_error"))).toBe(
      "The download stopped: the file could not be written to the drive.",
    );
    expect(downloadFailedText(failed("bad_reply"))).toMatch(/the server's answer was not the file/);
    expect(downloadFailedText(failed("lost"))).toBe("The download stopped: the connection was lost.");
    const lost = failed("lost");
    const partway = { ...lost, download: { ...lost.download, done: 21 * 1024 * 1024, total: 48 * 1024 * 1024 } };
    expect(downloadFailedText(partway)).toMatch(/^The connection was lost at 21.* of 48.*\.$/);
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

  it("drops a status older than the one shown", async () => {
    let answer: (st: api.UpdateStatus) => void = () => undefined;
    let send: (st: api.UpdateStatus) => void = () => undefined;
    vi.mocked(api.updateStatus).mockImplementationOnce(() => new Promise((resolve) => (answer = resolve)));
    vi.mocked(api.onUpdatesChanged).mockImplementationOnce((fn) => {
      send = fn;
      return () => undefined;
    });
    const stop = start();
    send(updateStatusOf({ rev: 2, checking: true }));
    answer(updateStatusOf({ rev: 1 }));
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(status.value?.rev).toBe(2);
    expect(status.value?.checking).toBe(true);
    stop();
  });

  it("shows a failed read of the status, and lets it go once a read works", async () => {
    vi.mocked(api.updateStatus).mockRejectedValueOnce(new Error("no answer"));
    expect(await read()).toBeNull();
    expect(refused.value).not.toBeNull();
    expect(await read()).not.toBeNull();
    expect(refused.value).toBeNull();
  });
});
