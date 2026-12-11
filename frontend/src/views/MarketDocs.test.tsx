// An extension's README, what was checked and its release notes (boards
// 208 and 210), over a fake API: the README read apart and drawn as text,
// the about line with Try again when it fails, the checks with who ran
// them, each version's notes, and Updates' What changed.

import { fireEvent, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";
import { openSettingsAt, startedApp } from "../test/app";
import { extensionFixture } from "../test/fakeExtensions";
import { itemFixture, sourceFixture } from "../test/fakeMarket";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

async function opened() {
  const { api } = await startedApp();
  const fake = controlsOf(api);
  await import("../extensions");
  await import("../marketupdates");
  const set = await openSettingsAt();
  set.goTo("extensions");
  return { api, fake };
}

const ready = sourceFixture({ status: "ready", fingerprint: "k7qx 2mfa", checkedMs: 1_764_770_000_000, items: 1 });

const documented = itemFixture({
  readme: true,
  notes: "- Reads **dead** pages again.",
  checks: [
    { id: "package", by: "source" },
    { id: "conformance", by: "publisher" },
    { id: "made-up", by: "source" },
  ],
});

async function openPage(): Promise<HTMLElement> {
  fireEvent.click(await screen.findByRole("radio", { name: "Browse" }));
  fireEvent.click(await screen.findByRole("button", { name: "Dead link checker" }));
  await screen.findByRole("heading", { name: "What was checked" });
  return document.body;
}

describe("An extension's page", () => {
  it("reads its README apart and draws it as text, links and HTML not followed", async () => {
    const { api, fake } = await opened();
    fake.market({ on: true, sources: [ready] }, [documented]);
    api.marketReadme.mockResolvedValueOnce(
      "# Dead links\n\nChecks [each page](https://example.com) <img src=x onerror=alert(1)>.\n\n- one\n- two\n",
    );
    const page = await openPage();
    expect(await within(page).findByText("Dead links")).toBeTruthy();
    expect(api.marketReadme).toHaveBeenCalledWith("smidja-explorer-extensions", "smidja.dead-links", "0.2.0");
    expect(
      within(page)
        .getAllByRole("listitem")
        .map((li) => li.textContent),
    ).toEqual(expect.arrayContaining(["one", "two"]));
    expect(page.querySelector("img, a[href='https://example.com']")).toBeNull();
    expect(within(page).getByText(/each page/).textContent).not.toContain("<");
  });

  it("keeps the about line when the README fails, and tries again", async () => {
    const { api, fake } = await opened();
    fake.market({ on: true, sources: [ready] }, [documented]);
    api.marketReadme.mockRejectedValueOnce({ code: "unavailable", reason: "market_unreachable", message: "no" });
    const page = await openPage();
    expect(await within(page).findByText("Its README did not answer; this is the line from the list.")).toBeTruthy();
    expect(within(page).getByText("Tags the pictures whose page is gone with dead link.")).toBeTruthy();
    api.marketReadme.mockResolvedValueOnce("What it does, at length.");
    fireEvent.click(within(page).getByRole("button", { name: "Try again" }));
    expect(await within(page).findByText("What it does, at length.")).toBeTruthy();
  });

  it("asks for no README the list does not give", async () => {
    const { api, fake } = await opened();
    fake.market({ on: true, sources: [ready] }, [itemFixture()]);
    const page = await openPage();
    expect(within(page).getByText("The list says nothing of what was checked.")).toBeTruthy();
    expect(api.marketReadme).not.toHaveBeenCalled();
  });

  it("says what was checked and by whom, and each version's notes", async () => {
    const { fake } = await opened();
    fake.market({ on: true, sources: [ready] }, [documented]);
    const page = await openPage();
    expect(within(page).getByText("Its files and their hashes")).toBeTruthy();
    expect(within(page).getByText("Checked by smidja-explorer-extensions")).toBeTruthy();
    expect(within(page).getByText("Its publisher says it ran this")).toBeTruthy();
    expect(within(page).queryByText("made-up")).toBeNull();
    expect(within(page).getByRole("heading", { name: /What changed/ })).toBeTruthy();
    expect(within(page).getByText("dead").tagName).toBe("STRONG");
  });
});

describe("Updates", () => {
  it("opens the release notes of every version since the installed one", async () => {
    const { fake } = await opened();
    fake.extensions([extensionFixture({ source: "smidja-explorer-extensions", version: "0.1.0" })]);
    fake.market({ on: true, sources: [ready] });
    fake.marketUpdates({
      updates: [
        {
          id: "dead-links",
          name: "smidja.dead-links",
          source: "smidja-explorer-extensions",
          installed: "0.1.0",
          version: "0.3.0",
          level: "signed",
          title: { en: "Dead link checker" },
          waits: "",
          requires: "",
          asksMore: [],
          newKey: false,
          notes: [
            { version: "0.3.0", notes: "- Faster." },
            { version: "0.2.0", notes: "- Fewer false alarms." },
          ],
        },
      ],
      read: { sources: [ready], revoked: [] },
    });
    fireEvent.click(await screen.findByRole("radio", { name: /^Updates/ }));
    fireEvent.click(await screen.findByRole("button", { name: "What changed" }));
    const dialog = await screen.findByRole("dialog", { name: /^What changed in .*, 0\.1\.0 to 0\.3\.0$/ });
    expect(within(dialog).getByText("Faster.")).toBeTruthy();
    expect(within(dialog).getByText("Fewer false alarms.")).toBeTruthy();
    fireEvent.click(within(dialog).getByRole("button", { name: "Close" }));
    await vi.waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });
});
