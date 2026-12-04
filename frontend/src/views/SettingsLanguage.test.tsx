// Settings › Language (board 119), over a fake API: Same as Windows at
// first, and a choice shows at once and is stored.

import { fireEvent, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

/** The app started, the language read as the window reads it, and the section open. */
async function openLanguage() {
  const started = await startedApp();
  const uiLanguage = await import("../uilanguage");
  await uiLanguage.load();
  await openSettingsAt("Language");
  return { ...started, uiLanguage };
}

describe("Settings, language", () => {
  it("follows Windows until a language is chosen, then shows the choice at once", async () => {
    const { api } = await openLanguage();
    expect(screen.getByText("Windows is in English (United Kingdom), so the app is too.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Čeština" }));
    await vi.waitFor(() => expect(api.setLanguageChoice).toHaveBeenLastCalledWith("cs"));
    expect(await screen.findByRole("heading", { name: "Jazyk" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Podle Windows" })).toBeTruthy();
    expect(document.documentElement.lang).toBe("cs");
  });

  it("goes back to the language before when Go refuses the choice", async () => {
    const { api, uiLanguage } = await openLanguage();
    vi.mocked(api.setLanguageChoice).mockRejectedValueOnce(new Error("disk full"));
    fireEvent.click(screen.getByRole("button", { name: "Čeština" }));
    await vi.waitFor(() => expect(uiLanguage.choice.value).toBe("system"));
    expect(screen.getByRole("heading", { name: "Language" })).toBeTruthy();
  });
});
