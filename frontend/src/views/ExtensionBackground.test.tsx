// An extension's background line on its page (step 3.4): shown only when
// it offers one, off until switched on, and greyed without Suggest sources.

import { fireEvent, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";
import { openSettingsAt, startedApp } from "../test/app";
import { extensionFixture } from "../test/fakeExtensions";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const offered = { offered: true, on: false, perMinute: 6 };

async function page(over: Parameters<typeof extensionFixture>[0]) {
  const { api } = await startedApp();
  controlsOf(api).extensions([extensionFixture(over)]);
  await import("../extensions");
  (await import("../live")).partOf("extensions")?.listen?.();
  const set = await openSettingsAt();
  set.goTo("extensions");
  fireEvent.click(await screen.findByText("Dead links"));
  await screen.findByText("Which files");
  return api;
}

describe("the background line's switch", () => {
  it("is not shown for an extension that does not offer it", async () => {
    await page({});
    expect(screen.queryByRole("switch", { name: "Look for sources in the background" })).toBeNull();
  });

  it("is off until switched on, and switches the line on", async () => {
    const api = await page({ background: offered, granted: ["file.facts", "sources.claim"] });
    const sw = await screen.findByRole("switch", { name: "Look for sources in the background" });
    expect(sw.getAttribute("aria-checked")).toBe("false");
    expect(screen.getByText(/at most 6 a minute/)).toBeTruthy();
    fireEvent.click(sw);
    await vi.waitFor(() => expect(api.setExtensionBackground).toHaveBeenCalledWith("dead-links", true));
  });

  it("is greyed, saying why, without Suggest sources", async () => {
    await page({ background: offered, granted: ["file.facts"] });
    const sw = await screen.findByRole("switch", { name: "Look for sources in the background" });
    expect(sw.hasAttribute("disabled") || sw.getAttribute("aria-disabled") === "true").toBe(true);
    expect(screen.getByText("Needs Suggest sources, above.")).toBeTruthy();
  });
});
