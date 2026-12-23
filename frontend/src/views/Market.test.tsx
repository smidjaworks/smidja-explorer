// The Extensions tab's marketplace (boards 206 to 211, 223 to 226), over a
// fake API: Discover before the switch is on, the sources as the app ships
// them in Settings › Extensions (not open yet, no key yet), Add a source,
// the cards, an extension's page and Install through the same review as a
// file, Updates, and a revoked one.

import { fireEvent, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";
import { extensionsView, openExtensionsTab, openSettingsAt, startedApp } from "../test/app";
import { extensionFixture } from "../test/fakeExtensions";
import { itemFixture, reviewFixture, sourceFixture } from "../test/fakeMarket";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

async function opened() {
  const { api } = await startedApp();
  const fake = controlsOf(api);
  await import("../extensions");
  (await import("../live")).partOf("extensions")?.listen?.();
  await openExtensionsTab("installed");
  return { api, fake };
}

/** A static source with a key, read, listing the dead-link checker. */
const ready = sourceFixture({ status: "ready", fingerprint: "k7qx 2mfa", checkedMs: 1_764_770_000_000, items: 1 });

describe("the Extensions tab's Discover", () => {
  it("says what reaching the marketplace means before the switch is on, and asks nothing", async () => {
    const { api } = await opened();
    await extensionsView("Discover");
    expect(await screen.findByText("Discover extensions others have published")).toBeTruthy();
    expect(screen.getByText("What is never sent")).toBeTruthy();
    expect(api.refreshMarket).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("switch", { name: "Reach the marketplace" }));
    await vi.waitFor(() => expect(api.switchMarket).toHaveBeenCalledWith(true));
  });

  it("shows the sources as shipped: the marketplace not open yet, the static source with no key yet", async () => {
    const { api, fake } = await opened();
    fake.market({ on: true });
    await extensionsView("Discover");
    expect(await screen.findByText("No list of extensions can be read yet")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Open Sources" }));
    const set = await openSettingsAt();
    expect(set.section.value).toBe("extensions");
    expect(await screen.findByText("Not open yet")).toBeTruthy();
    expect(screen.getByText("No key yet")).toBeTruthy();
    expect(screen.getAllByText("Built in")).toHaveLength(2);
    expect(api.removeMarketSource).not.toHaveBeenCalled();
  });

  it("adds a source after its key's fingerprint is confirmed", async () => {
    const { api, fake } = await opened();
    fake.market({ on: true });
    await extensionsView("Discover");
    fireEvent.click(await screen.findByRole("button", { name: "Open Sources" }));
    await openSettingsAt();
    fireEvent.click(await screen.findByRole("button", { name: "Add a source…" }));
    const add = await screen.findByRole("dialog", { name: "Add a source" });
    fireEvent.input(within(add).getByRole("textbox", { name: "Address" }), {
      target: { value: "https://tools.kanaworks.jp/smidja/" },
    });
    fireEvent.input(within(add).getByRole("textbox", { name: "Its publisher's public key" }), {
      target: { value: "ed25519:q3mv" },
    });
    fireEvent.click(within(add).getByRole("button", { name: "Check the key" }));
    const trust = await screen.findByRole("dialog", { name: "Trust the key of tools.kanaworks.jp?" });
    expect(within(trust).getByText("q3mv 8tza 1kce 77rd")).toBeTruthy();
    fireEvent.click(within(trust).getByRole("button", { name: "Add the source" }));
    await vi.waitFor(() =>
      expect(api.addMarketSource).toHaveBeenCalledWith(
        "tools.kanaworks.jp",
        "https://tools.kanaworks.jp/smidja/",
        "ed25519:q3mv",
        "q3mv 8tza 1kce 77rd",
      ),
    );
    expect(await screen.findByText("Added by you")).toBeTruthy();
  });

  it("reads the sources once, shows a card, and installs through the same review as a file", async () => {
    const { api, fake } = await opened();
    fake.market({ on: true, sources: [ready] }, [itemFixture()]);
    await extensionsView("Discover");
    const card = await screen.findByRole("article", { name: "Dead link checker" });
    expect(api.refreshMarket).toHaveBeenCalledTimes(1);
    expect(within(card).getByText("Signed")).toBeTruthy();
    fireEvent.click(within(card).getByRole("button", { name: "Dead link checker" }));
    expect(await screen.findByRole("heading", { name: "Dead link checker" })).toBeTruthy();
    expect(screen.getByText("Who signed it")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Install 0.2.0…" }));
    const review = await screen.findByRole("dialog", { name: "Install Dead links?" });
    expect(api.reviewMarketItem).toHaveBeenCalledWith("smidja-explorer-extensions", "smidja.dead-links", "");
    expect(api.installMarketItem).toHaveBeenCalledWith("smidja-explorer-extensions", "smidja.dead-links", []);
    expect(within(review).getByRole("heading", { name: "Where it was downloaded from" })).toBeTruthy();
    expect(within(review).getByText("https://smidjaworks.github.io/smidja-explorer-extensions/")).toBeTruthy();
    expect(within(review).getByRole("heading", { name: "What was checked" })).toBeTruthy();
    expect(within(review).getByText("Its files and their hashes")).toBeTruthy();
    fireEvent.click(within(review).getByRole("button", { name: "Cancel" }));
    await vi.waitFor(() => expect(api.removeExtension).toHaveBeenCalledWith("dead-links", false));
  });

  it("shows an extension's own picture on its card and its page, and the app's icon when the picture fails", async () => {
    const { fake } = await opened();
    const iconSrc = `/marketicon/${"ab".repeat(32)}`;
    fake.market({ on: true, sources: [ready] }, [itemFixture({ iconSrc })]);
    await extensionsView("Discover");
    const card = await screen.findByRole("article", { name: "Dead link checker" });
    const picture = (at: ParentNode): Element | null => at.querySelector(`.ap-exticon img[src="${iconSrc}"]`);
    expect(picture(card)).toBeTruthy();
    fireEvent.click(within(card).getByRole("button", { name: "Dead link checker" }));
    await screen.findByText("Who signed it");
    const head = document.querySelector(".market__head");
    const drawn = head ? picture(head) : null;
    if (head === null || drawn === null) throw new Error("the page has no picture");
    fireEvent.error(drawn);
    await vi.waitFor(() => expect(picture(head)).toBeNull());
    expect(head.querySelector(".ap-exticon svg")).toBeTruthy();
  });

  it("says no time before any source was read", async () => {
    const { fake } = await opened();
    fake.market({ on: true, sources: [sourceFixture({ status: "ready", items: 1 })] }, [itemFixture()]);
    await extensionsView("Discover");
    expect(await screen.findByText(/not read yet/)).toBeTruthy();
    expect(screen.getByText(/not read yet/).textContent).toMatch(/^\d+ extensions? · 1 source · not read yet$/);
    expect(screen.queryByText(/ · read /)).toBeNull();
  });

  it("names a failing source over the cards of the others", async () => {
    const { fake } = await opened();
    const broken = sourceFixture({
      id: "kana",
      name: "tools.kanaworks.jp",
      status: "ready",
      failed: "expired",
      owner: true,
    });
    fake.market({ on: true, sources: [ready, broken] }, [itemFixture()]);
    await extensionsView("Discover");
    expect(await screen.findByText("tools.kanaworks.jp's list is out of date.")).toBeTruthy();
    expect(await screen.findByRole("article", { name: "Dead link checker" })).toBeTruthy();
  });
});

describe("the Extensions tab's Updates", () => {
  it("lists an update from the source it came from, and opens its review", async () => {
    const { api, fake } = await opened();
    fake.extensions([extensionFixture({ source: "smidja-explorer-extensions", version: "0.1.0" })]);
    fake.market({ on: true, sources: [ready] });
    fake.marketUpdates({
      updates: [
        {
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
        },
      ],
      read: { sources: [ready], revoked: [] },
    });
    await extensionsView("Updates");
    const table = await screen.findByRole("list", { name: "Updates" });
    expect(within(table).getByText("0.2.0 waiting")).toBeTruthy();
    const column = within(screen.getByRole("navigation", { name: "Extensions" }));
    expect(column.getByRole("button", { name: /^Updates/ }).textContent).toContain("1");
    api.reviewMarketItem.mockResolvedValueOnce(
      reviewFixture({ case: "update", installed: "0.1.0", file: "reflib-market-7.smidja-extension" }),
    );
    fireEvent.click(within(table).getByRole("button", { name: "Review…" }));
    await vi.waitFor(() =>
      expect(api.reviewMarketItem).toHaveBeenCalledWith("smidja-explorer-extensions", "smidja.dead-links", "0.2.0"),
    );
    const review = await screen.findByRole("dialog", { name: /^Update Dead links/ });
    expect(within(review).queryByText(/reflib-market/)).toBeNull();
    expect(within(review).getByRole("heading", { name: "Where it was downloaded from" })).toBeTruthy();
    expect(within(review).getByText("https://smidjaworks.github.io/smidja-explorer-extensions/")).toBeTruthy();
    expect(within(review).getByText("Its files and their hashes")).toBeTruthy();
  });

  it("says the extension a source revoked, switched off, with Remove", async () => {
    const { fake } = await opened();
    fake.extensions([
      extensionFixture({
        on: false,
        off: "revoked",
        revoked: "its key was stolen",
        source: "smidja-explorer-extensions",
      }),
    ]);
    const table = await screen.findByRole("list", { name: "Installed extensions" });
    expect(within(table).getByText("Revoked, switched off")).toBeTruthy();
    fireEvent.click(within(table).getByText("Dead links"));
    expect(await screen.findByText(/was revoked by smidja-explorer-extensions/)).toBeTruthy();
    expect(screen.getByRole("switch", { name: "On" })).toHaveProperty("disabled", true);
  });
});
