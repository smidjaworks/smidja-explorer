// Board 208, one installed from a file that a source lists signed by the
// same key: the page offers the source's updates, asks first naming the
// source, its address and the key, and takes them over on Get updates.

import { fireEvent, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";
import { extensionsView, openExtensionsTab, startedApp } from "../test/app";
import { extensionFixture } from "../test/fakeExtensions";
import { itemFixture, sourceFixture } from "../test/fakeMarket";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

async function opened() {
  const { api } = await startedApp();
  const fake = controlsOf(api);
  await import("../extensions");
  await openExtensionsTab("installed");
  return { api, fake };
}

const ready = sourceFixture({ status: "ready", fingerprint: "k7qx 2mfa", items: 1 });

describe("Taking over a file's updates", () => {
  it("asks first, naming the source, its address and the key, then takes them over", async () => {
    const { api, fake } = await opened();
    fake.extensions([extensionFixture({ id: "dead-links", signer: "ed25519:k7qx2mfa" })]);
    fake.market({ on: true, sources: [ready] }, [itemFixture({ installed: "0.1.0", from: "", takeOver: true })]);
    await extensionsView("Discover");
    fireEvent.click(await screen.findByRole("button", { name: "Dead link checker" }));
    fireEvent.click(await screen.findByRole("button", { name: "Get updates from smidja-explorer-extensions…" }));
    expect(await screen.findByText("Get updates for Dead link checker from smidja-explorer-extensions?")).toBeTruthy();
    expect(screen.getByText(/smidjaworks\.github\.io\/smidja-explorer-extensions\/.*K7QX 2MFA/)).toBeTruthy();
    expect(api.takeOverMarketItem).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Get updates" }));
    await vi.waitFor(() =>
      expect(api.takeOverMarketItem).toHaveBeenCalledWith("smidja-explorer-extensions", "smidja.dead-links"),
    );
  });

  it("is not offered for another key: the page says it is updated only from where it came", async () => {
    const { fake } = await opened();
    fake.extensions([extensionFixture({ id: "dead-links", signer: "ed25519:other" })]);
    fake.market({ on: true, sources: [ready] }, [itemFixture({ installed: "0.1.0", from: "" })]);
    await extensionsView("Discover");
    fireEvent.click(await screen.findByRole("button", { name: "Dead link checker" }));
    expect(await screen.findByText(/It is updated only from there/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Get updates from/ })).toBeNull();
  });

  it("offers no Install while another publisher's extension has its ID, and says why", async () => {
    const { fake } = await opened();
    fake.extensions([extensionFixture({ id: "dead-links" })]);
    fake.market({ on: true, sources: [ready] }, [itemFixture({ takenBy: "kana.dead-links" })]);
    await extensionsView("Discover");
    expect(await screen.findByText("Its ID is in use")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Dead link checker" }));
    expect(await screen.findByText(/kana\.dead-links, installed here, has the same ID/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: /^Install 0/ })).toBeNull();
    expect(screen.getByRole("button", { name: "Open on Installed" })).toBeTruthy();
  });
});
