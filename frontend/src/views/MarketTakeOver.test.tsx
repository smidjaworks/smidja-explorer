// Board 208, one installed from a file that a source lists signed by the
// same key: the page offers the source's updates, asks first naming the
// source, its address and the key, and takes them over on Get updates.

import { fireEvent, screen } from "@testing-library/preact";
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
  const set = await openSettingsAt();
  set.goTo("extensions");
  return { api, fake };
}

const ready = sourceFixture({ status: "ready", fingerprint: "k7qx 2mfa", items: 1 });

describe("Taking over a file's updates", () => {
  it("asks first, naming the source, its address and the key, then takes them over", async () => {
    const { api, fake } = await opened();
    fake.extensions([extensionFixture({ id: "dead-links", signer: "ed25519:k7qx2mfa" })]);
    fake.market({ on: true, sources: [ready] }, [itemFixture({ installed: "0.1.0", from: "", takeOver: true })]);
    fireEvent.click(await screen.findByRole("radio", { name: "Browse" }));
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
    fireEvent.click(await screen.findByRole("radio", { name: "Browse" }));
    fireEvent.click(await screen.findByRole("button", { name: "Dead link checker" }));
    expect(await screen.findByText(/It is updated only from there/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Get updates from/ })).toBeNull();
  });
});
