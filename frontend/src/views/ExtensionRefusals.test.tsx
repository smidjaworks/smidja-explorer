// What the Extensions tab says when something did not go (board 210), over
// a fake API: a change refused shows over whichever view is shown, a first
// read that failed says so with Try again, the others' Install and Review
// are off while a package is on its way, and a revoked extension is not
// switched on from its row's menu either, nor checked.

import { fireEvent, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { ExtensionReview, MarketUpdate } from "../api";
import { extensionsView, openExtensionsTab, startedApp } from "../test/app";
import { controlsOf } from "../test/fakeApi";
import { extensionFixture } from "../test/fakeExtensions";
import { itemFixture, reviewFixture, sourceFixture } from "../test/fakeMarket";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const SOURCE = "smidja-explorer-extensions";
const ready = sourceFixture({ status: "ready", fingerprint: "k7qx 2mfa", checkedMs: 1_764_770_000_000, items: 2 });

async function opened() {
  const { api } = await startedApp();
  const fake = controlsOf(api);
  await import("../extensions");
  const live = await import("../live");
  live.partOf("extensions")?.listen?.();
  await openExtensionsTab("installed");
  return { api, fake };
}

const update = (id: string): MarketUpdate => ({
  id,
  name: `smidja.${id}`,
  source: SOURCE,
  installed: "0.1.0",
  version: "0.2.0",
  level: "signed",
  title: { en: id },
  waits: "",
  requires: "",
  asksMore: [],
  newKey: false,
  notes: [],
});

const refusal = (message: string) => ({ cause: { code: "unnamed", message } });

describe("a change refused", () => {
  it("shows on Updates, where the update was started, and on every other view until it is closed", async () => {
    const { api, fake } = await opened();
    fake.extensions([extensionFixture({ source: SOURCE, version: "0.1.0" })]);
    fake.market({ on: true, sources: [ready] }, [itemFixture()]);
    fake.marketUpdates({ updates: [update("dead-links")], read: { sources: [ready], revoked: [] } });
    api.reviewMarketItem.mockResolvedValueOnce(reviewFixture({ case: "update", installed: "0.1.0" }));
    api.installMarketItem.mockRejectedValueOnce(refusal("the folder is in use"));
    await extensionsView("Updates");
    fireEvent.click(await screen.findByRole("button", { name: "Review…" }));
    const dialog = await screen.findByRole("dialog");
    fireEvent.click(within(dialog).getByRole("button", { name: "Update" }));
    expect(await screen.findByText(/the folder is in use/)).toBeTruthy();
    await extensionsView("Discover");
    expect(await screen.findByRole("button", { name: "Dead link checker" })).toBeTruthy();
    expect(screen.getAllByText(/the folder is in use/)).toHaveLength(1);
    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(screen.queryByText(/the folder is in use/)).toBeNull();
  });
});

describe("a first read that failed", () => {
  it("says so on Updates and on an extension's page, and Try again reads again", async () => {
    const { api, fake } = await opened();
    fake.market({ on: true, sources: [ready] }, [itemFixture()]);
    api.marketUpdates.mockRejectedValueOnce(refusal("no library"));
    await extensionsView("Updates");
    expect(await screen.findByText("The updates could not be looked for")).toBeTruthy();
    expect(screen.queryByText(/Reading the sources your extensions came from/)).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByText("Every extension is up to date")).toBeTruthy();
    expect(screen.queryByText("The updates could not be looked for")).toBeNull();
    await extensionsView("Discover");
    api.marketItem.mockRejectedValueOnce(refusal("no item"));
    fireEvent.click(await screen.findByRole("button", { name: "Dead link checker" }));
    expect(await screen.findByText("This extension's page could not be read")).toBeTruthy();
    expect(screen.queryByText("Reading its page…")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByRole("button", { name: "Install 0.2.0…" })).toBeTruthy();
  });

  it("says so on Discover and Updates when the switch itself could not be read", async () => {
    const { api } = await startedApp();
    api.marketState.mockRejectedValue(refusal("no library"));
    await openExtensionsTab("discover");
    expect(await screen.findByText("The marketplace could not be read")).toBeTruthy();
    await extensionsView("Updates");
    expect(await screen.findByText("The marketplace could not be read")).toBeTruthy();
    api.marketState.mockReset(); // as the fake answers
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    await vi.waitFor(() => expect(screen.queryByText("The marketplace could not be read")).toBeNull());
  });
});

describe("while a package is on its way", () => {
  it("turns the others' Install and Review off with the reason, not its own nor Open", async () => {
    const { api, fake } = await opened();
    fake.extensions([extensionFixture({ source: SOURCE, version: "0.1.0" }), extensionFixture({ id: "rules" })]);
    fake.market({ on: true, sources: [ready] }, [
      itemFixture({ name: "smidja.rules", title: { en: "Rule engine" }, installed: "0.1.0", from: SOURCE }),
      itemFixture({ name: "smidja.tags", title: { en: "Tag translator" } }),
    ]);
    fake.marketUpdates({ updates: [update("dead-links"), update("rules")], read: { sources: [ready], revoked: [] } });
    let answer: (r: ExtensionReview) => void = () => undefined;
    api.reviewMarketItem.mockReturnValueOnce(new Promise((done) => (answer = done)));
    await extensionsView("Updates");
    const [own, other] = await screen.findAllByRole("button", { name: "Review…" });
    if (!own || !other) throw new Error("two rows to review");
    fireEvent.click(own);
    await vi.waitFor(() => expect(other.getAttribute("aria-disabled")).toBe("true"));
    expect(own.getAttribute("aria-disabled")).not.toBe("true");
    expect(other.getAttribute("title")).toBe("Another extension is being downloaded; one at a time");
    await extensionsView("Discover");
    expect((await screen.findByRole("button", { name: "Install" })).getAttribute("aria-disabled")).toBe("true");
    expect(screen.getByRole("button", { name: "Open" }).getAttribute("aria-disabled")).not.toBe("true");
    answer(reviewFixture({ case: "update", installed: "0.1.0" }));
    await vi.waitFor(() =>
      expect(screen.getByRole("button", { name: "Install", hidden: true }).getAttribute("aria-disabled")).not.toBe(
        "true",
      ),
    );
  });
});

describe("a revoked extension", () => {
  it("is not switched on from its row's menu, as its switch is locked", async () => {
    const { fake } = await opened();
    fake.extensions([extensionFixture({ on: false, off: "revoked" })]);
    const list = await screen.findByRole("list", { name: "Installed extensions" });
    fireEvent.contextMenu(within(list).getByRole("listitem"));
    const item = await screen.findByRole("menuitem", { name: /Switch on/ });
    expect(item.hasAttribute("disabled") || item.getAttribute("aria-disabled") === "true").toBe(true);
  });

  it("is not checked from its page, which says why", async () => {
    const { api, fake } = await opened();
    fake.extensions([extensionFixture({ on: false, off: "revoked" })]);
    await screen.findByRole("list", { name: "Installed extensions" });
    fireEvent.click(await screen.findByText("Dead links"));
    const check = await screen.findByRole("button", { name: "Check" });
    await vi.waitFor(() => expect(check.getAttribute("aria-disabled")).toBe("true"));
    expect(check.getAttribute("title")).toBe("Its source revoked this version or its key.");
    fireEvent.click(check);
    expect(api.testExtension).not.toHaveBeenCalled();
  });
});
