// The marketplace's later parts (boards 209 to 211, 223 to 227), over a fake
// API: the least level to install in Settings › Extensions and Below your
// least level, Updates saying what waits and what changes with Review all
// and the daily check's toast, Update waiting on Installed, a download's
// bytes and Cancel, a source renamed, versions revoked, and an installed
// one's source by name.

import { fireEvent, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { MarketUpdate } from "../api";
import { controlsOf } from "../test/fakeApi";
import { extensionsView, openExtensionsTab, openSettingsAt, startedApp } from "../test/app";
import { extensionFixture } from "../test/fakeExtensions";
import { itemFixture, sourceFixture } from "../test/fakeMarket";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

async function opened() {
  const { api } = await startedApp();
  const fake = controlsOf(api);
  await import("../extensions");
  await import("../marketinstall");
  await import("../marketupdates");
  const live = await import("../live");
  for (const part of ["extensions", "marketinstall", "marketupdates"]) live.partOf(part)?.listen?.();
  await openExtensionsTab("installed");
  return { api, fake };
}

/** Settings › Extensions as well, its switches and sources (board 227). */
async function withSettings(): Promise<void> {
  const set = await openSettingsAt();
  set.goTo("extensions");
}

const ready = sourceFixture({ status: "ready", fingerprint: "k7qx 2mfa", checkedMs: 1_764_770_000_000, items: 1 });

const update = (over: Partial<MarketUpdate> = {}): MarketUpdate => ({
  id: "dead-links",
  name: "smidja.dead-links",
  source: "smidja-explorer-extensions",
  installed: "0.1.0",
  version: "0.2.0",
  level: "signed",
  title: { en: "Dead link checker" },
  waits: "",
  requires: "",
  asksMore: [],
  newKey: false,
  notes: [],
  ...over,
});

describe("The least level to install", () => {
  it("is set in Settings › Extensions, and names those installed below it", async () => {
    const { api, fake } = await opened();
    fake.extensions([extensionFixture({ belowLevel: true, signer: "ed25519:k7qx" })]);
    await withSettings();
    expect(await screen.findByText("The least level to install")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Install only extensions that are at least" }));
    fireEvent.click(await screen.findByRole("menuitemradio", { name: /Reviewed/ }));
    await vi.waitFor(() => expect(api.setExtensionMinLevel).toHaveBeenCalledWith("reviewed"));
    const table = await screen.findByRole("list", { name: "Installed extensions" });
    expect(within(table).getByText("Below your least level")).toBeTruthy();
    expect(await screen.findByText(/1 installed extension is below Reviewed: Dead links/)).toBeTruthy();
  });

  it("turns Install off on a page below it, with the setting a press away", async () => {
    const { fake } = await opened();
    fake.market({ on: true, sources: [ready] }, [itemFixture({ belowLevel: true })]);
    fake.extensions([extensionFixture({ id: "other" })]);
    await extensionsView("Discover");
    fireEvent.click(await screen.findByRole("button", { name: "Dead link checker" }));
    expect(await screen.findByText(/This computer installs only/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Install 0.2.0…" })).toHaveProperty("disabled", true);
    fireEvent.click(screen.getByRole("button", { name: "Open the setting" }));
    const set = await openSettingsAt();
    expect(set.section.value).toBe("extensions");
    expect(await screen.findByText("The least level to install")).toBeTruthy();
  });
});

describe("Updates", () => {
  it("say what waits and what changes, and Review all reviews every one offered", async () => {
    const { api, fake } = await opened();
    fake.extensions([
      extensionFixture({ source: "smidja-explorer-extensions", version: "0.1.0" }),
      extensionFixture({ id: "rules", source: "smidja-explorer-extensions", version: "1.0.0" }),
    ]);
    fake.market({ on: true, sources: [ready] });
    fake.marketUpdates({
      updates: [
        update({ asksMore: ["file.preview"], newKey: true }),
        update({
          id: "rules",
          name: "smidja.rules",
          installed: "1.0.0",
          version: "2.0.0",
          waits: "app",
          requires: ">=9.0.0",
        }),
      ],
      read: { sources: [ready], revoked: [] },
    });
    await extensionsView("Updates");
    const table = await screen.findByRole("list", { name: "Updates" });
    expect(within(table).getByText("Asks for 1 more: A preview; a new key")).toBeTruthy();
    expect(within(table).getByText("Waiting for a newer smidja explorer")).toBeTruthy();
    const reviews = within(table).getAllByRole("button", { name: "Review…" });
    expect(reviews.map((b) => b.hasAttribute("disabled") || b.getAttribute("aria-disabled") === "true")).toEqual([
      false,
      true,
    ]);
    fireEvent.click(screen.getByRole("button", { name: "Review all…" }));
    const dialog = await screen.findByRole("dialog", { name: "Update 1 extension?" });
    await vi.waitFor(() => expect(api.reviewMarketItem).toHaveBeenCalledTimes(1));
    fireEvent.click(await within(dialog).findByRole("button", { name: "Update 1" }));
    await vi.waitFor(() =>
      expect(api.installMarketItem).toHaveBeenCalledWith("smidja-explorer-extensions", "smidja.dead-links", []),
    );
  });

  it("switch the daily check in Settings, toast what it found, and mark the update waiting on Installed", async () => {
    const { api, fake } = await opened();
    fake.extensions([extensionFixture({ source: "smidja-explorer-extensions", version: "0.1.0" })]);
    fake.market({ on: true, sources: [ready] });
    await withSettings();
    fireEvent.click(await screen.findByRole("switch", { name: "Look for extension updates once a day" }));
    await vi.waitFor(() => expect(api.setMarketDaily).toHaveBeenCalledWith(true));
    fake.marketChecked({ updates: [update()], read: { sources: [ready], revoked: [] } }, 1);
    const { notice } = await import("../notice");
    await vi.waitFor(() => expect(notice.value).toEqual({ kind: "extensionUpdates", count: 1 }));
    const { sentence } = await import("./Notice");
    expect(sentence({ kind: "extensionUpdates", count: 1 })).toBe("1 extension update to review.");
    await extensionsView("Installed");
    const table = await screen.findByRole("list", { name: "Installed extensions" });
    expect(within(table).getByText("0.2.0 waiting")).toBeTruthy();
  });
});

describe("Install, sources and versions", () => {
  it("shows Installed, none yet, the first ones the lists read hold, and each source's state under its name, asking nothing", async () => {
    const { api } = await startedApp();
    const fake = controlsOf(api);
    fake.market({ on: true, sources: [ready] }, [itemFixture()]);
    await import("../extensions");
    const live = await import("../live");
    live.partOf("extensions")?.listen?.();
    await openExtensionsTab("installed");
    expect(await screen.findByText("To start with")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Dead link checker" })).toBeTruthy();
    expect(screen.queryByText("Or add a package from a file:")).toBeNull();
    const nav = screen.getByRole("navigation", { name: "Extensions" });
    const row = await within(nav).findByRole("button", { name: /smidja-explorer-extensions/ });
    expect(row.querySelector(".ap-row__detail")?.textContent).toMatch(/^Read /);
    expect(api.refreshMarket).not.toHaveBeenCalled();
  });

  it("shows a download's bytes with Cancel, which stops it", async () => {
    const { api, fake } = await opened();
    fake.market({ on: true, sources: [ready] }, [itemFixture()]);
    let release = (): void => {};
    api.reviewMarketItem.mockImplementationOnce(
      () =>
        new Promise((_, reject) => {
          release = () => reject({ cause: { code: "invalid", reason: "market_canceled", message: "cancelled" } });
        }),
    );
    await extensionsView("Discover");
    fireEvent.click(await screen.findByRole("button", { name: "Dead link checker" }));
    fireEvent.click(await screen.findByRole("button", { name: "Install 0.2.0…" }));
    fake.marketDownloaded({
      source: "smidja-explorer-extensions",
      name: "smidja.dead-links",
      got: 1_000_000,
      size: 4_200_000,
    });
    expect(await screen.findByText("976.6 kB of 4 MB")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    await vi.waitFor(() =>
      expect(api.cancelMarketItem).toHaveBeenCalledWith("smidja-explorer-extensions", "smidja.dead-links"),
    );
    release();
    expect(await screen.findByRole("button", { name: "Install 0.2.0…" })).toBeTruthy();
    expect(screen.queryByText("The marketplace refused that")).toBeNull();
  });

  it("keeps a download its source stopped answering on its row, paused with Try again (board 209)", async () => {
    const { api, fake } = await opened();
    fake.market({ on: true, sources: [ready] }, [itemFixture()]);
    let stop = (): void => {};
    api.reviewMarketItem.mockImplementationOnce(
      () =>
        new Promise((_, reject) => {
          stop = () =>
            reject({
              cause: {
                code: "unavailable",
                reason: "market_unreachable",
                message: "no answer",
                values: { source: "smidja-explorer-extensions", code: "unreachable" },
              },
            });
        }),
    );
    await extensionsView("Discover");
    fireEvent.click(await screen.findByRole("button", { name: "Dead link checker" }));
    fireEvent.click(await screen.findByRole("button", { name: "Install 0.2.0…" }));
    fake.marketDownloaded({
      source: "smidja-explorer-extensions",
      name: "smidja.dead-links",
      got: 1_000_000,
      size: 4_200_000,
    });
    expect(await screen.findByText("976.6 kB of 4 MB")).toBeTruthy();
    stop();
    expect(await screen.findByText("Waiting for the source")).toBeTruthy();
    expect(screen.getByText("976.6 kB of 4 MB")).toBeTruthy();
    expect(screen.queryByText("The marketplace refused that")).toBeNull();
    api.reviewMarketItem.mockRejectedValueOnce({
      cause: {
        code: "invalid",
        reason: "market_package",
        message: "not the package",
        values: { source: "smidja-explorer-extensions", name: "smidja.dead-links", code: "check_failed" },
      },
    });
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByText("Failed check")).toBeTruthy();
    expect(screen.getByText(/Its SHA-256 is not the one the list gives/)).toBeTruthy();
    expect(api.reviewMarketItem).toHaveBeenCalledTimes(2);
  });

  it("renames a source the owner added", async () => {
    const { api, fake } = await opened();
    const kana = sourceFixture({ id: "kana", name: "kana", owner: true, status: "ready", checkedMs: 1, items: 1 });
    fake.market({ on: true, sources: [ready, kana] }, [itemFixture()]);
    await withSettings();
    fireEvent.click(await screen.findByRole("button", { name: "More for kana" }));
    fireEvent.click(await screen.findByRole("menuitem", { name: "Rename…" }));
    const dialog = await screen.findByRole("dialog", { name: "Rename kana" });
    fireEvent.input(within(dialog).getByRole("textbox", { name: "Name" }), { target: { value: "Kana tools" } });
    fireEvent.click(within(dialog).getByRole("button", { name: "Rename" }));
    await vi.waitFor(() => expect(api.renameMarketSource).toHaveBeenCalledWith("kana", "Kana tools"));
  });

  it("lists a revoked version with its reason, and an installed one's source by name", async () => {
    const { api, fake } = await opened();
    fake.market({ on: true, sources: [ready] }, [itemFixture()]);
    api.marketItem.mockResolvedValueOnce({
      ...itemFixture(),
      versions: [itemFixture(), { ...itemFixture(), version: "0.1.0", revoked: "it tagged live pages", revokedMs: 1 }],
    });
    await extensionsView("Discover");
    fireEvent.click(await screen.findByRole("button", { name: "Dead link checker" }));
    const versions = await screen.findByRole("grid", { name: /versions/i });
    expect(within(versions).getByText("it tagged live pages")).toBeTruthy();
    fake.extensions([
      extensionFixture({ source: "smidja-explorer-extensions", sourceName: "smidja-explorer-extensions" }),
    ]);
    await extensionsView("Installed");
    fireEvent.click(within(await screen.findByRole("list", { name: "Installed extensions" })).getByText("Dead links"));
    expect(await screen.findByText("From smidja-explorer-extensions · 0.1.0")).toBeTruthy();
  });
});
