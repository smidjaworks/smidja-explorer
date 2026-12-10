// Settings › Extensions (boards 189 to 194), over a fake API: the empty
// list's Add from a file, Add from a folder and its review, the filters,
// the page with its permissions and Remove, the switch for all, and the
// toast of an extension switched off after failing.

import { fireEvent, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";
import { openSettingsAt, startedApp } from "../test/app";
import { extensionFixture } from "../test/fakeExtensions";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

async function opened(list = [extensionFixture()]) {
  const { api } = await startedApp();
  const fake = controlsOf(api);
  fake.extensions(list);
  const set = await openSettingsAt();
  set.goTo("extensions");
  return { api, fake };
}

describe("Settings › Extensions", () => {
  it("comes after Assistants, and starts with Add from a file when nothing is added", async () => {
    await opened([]);
    const names = screen.getAllByRole("button").map((b) => b.textContent);
    expect(names.indexOf("Extensions")).toBe(names.indexOf("Assistants (MCP)") + 1);
    expect(await screen.findByText("No extensions yet")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "From a file…" }));
    expect(await screen.findByRole("dialog", { name: "Add an extension from a file" })).toBeTruthy();
  });

  it("adds from a folder typed in its own dialog, then reviews it before anything runs", async () => {
    const { api } = await opened([]);
    fireEvent.click(await screen.findByRole("button", { name: "From a file…" }));
    const dialog = await screen.findByRole("dialog");
    fireEvent.click(within(dialog).getByRole("button", { name: "Cancel" }));
    const { startAdd } = await import("../extensions");
    startAdd("folder", "J:\\ext\\dead-links");
    const add = await screen.findByRole("dialog", { name: "Add an extension from a folder" });
    expect(within(add).getByRole("textbox", { name: "Folder" })).toHaveProperty("value", "J:\\ext\\dead-links");
    fireEvent.click(within(add).getByRole("button", { name: "Review" }));
    const review = await screen.findByRole("dialog", { name: "Install Dead links?" });
    expect(api.addExtensionFolder).toHaveBeenCalledWith("J:\\ext\\dead-links");
    expect(within(review).getByText("Only these tags: dead link. One step you can undo")).toBeTruthy();
    expect(within(review).getByText("the sites named in the files' sources")).toBeTruthy();
    fireEvent.click(within(review).getByRole("checkbox", { name: "Where it came from" }));
    fireEvent.click(within(review).getByRole("switch", { name: "Switch on after installing" }));
    fireEvent.click(within(review).getByRole("button", { name: "Install" }));
    await vi.waitFor(() => expect(api.switchExtension).toHaveBeenCalledWith("dead-links", true));
    expect(api.grantExtension).toHaveBeenCalledWith("dead-links", ["file.facts", "tags.add", "ui.command"]);
    const { notice } = await import("../notice");
    const xx = await import("../extensions");
    console.log("DBG", JSON.stringify(xx.list.value?.notice), notice.value, xx.list.value?.extensions.length);
    await vi.waitFor(() =>
      expect(notice.value).toEqual({ kind: "extensionAdded", id: "dead-links", name: "Dead links", on: true }),
    );
  });

  it("filters to what needs attention, and counts it in the section list", async () => {
    await opened([
      extensionFixture(),
      extensionFixture({
        id: "wayback",
        name: { en: "Wayback" },
        reach: "not_reachable",
        address: "http://127.0.0.1:8730",
      }),
    ]);
    const table = await screen.findByRole("grid", { name: "Installed extensions" });
    expect(within(table).getByText("Not reachable")).toBeTruthy();
    const sections = within(screen.getByRole("navigation", { name: "Sections of the settings" }));
    expect(sections.getByRole("button", { name: /^Extensions/ }).textContent).toContain("1");
    fireEvent.click(screen.getByRole("radio", { name: "Needs attention (1)" }));
    await vi.waitFor(() => expect(within(table).queryByText("Dead links")).toBeNull());
    expect(within(table).getByText("Wayback")).toBeTruthy();
  });

  it("opens a page with its permissions, grants one more, and removes it after asking", async () => {
    const { api } = await opened();
    fireEvent.click(await screen.findByText("Dead links"));
    expect(await screen.findByRole("heading", { level: 1, name: /Dead links/ })).toBeTruthy();
    fireEvent.click(screen.getByRole("checkbox", { name: "Add tags" }));
    expect(api.grantExtension).toHaveBeenCalledWith("dead-links", ["file.facts", "tags.add"]);
    expect(await screen.findByText("Timed out")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Remove…" }));
    const remove = await screen.findByRole("dialog", { name: "Remove Dead links?" });
    fireEvent.click(within(remove).getByRole("checkbox", { name: "Also remove what it found" }));
    fireEvent.click(within(remove).getByRole("button", { name: "Remove" }));
    await vi.waitFor(() => expect(api.removeExtension).toHaveBeenCalledWith("dead-links", true));
  });

  it("switches all off, with a banner that switches them on again", async () => {
    const { api } = await opened();
    fireEvent.click(await screen.findByRole("switch", { name: "Extensions on" }));
    expect(api.switchAllExtensions).toHaveBeenCalledWith(false);
    fireEvent.click(await screen.findByRole("button", { name: "Switch on" }));
    expect(api.switchAllExtensions).toHaveBeenCalledWith(true);
  });

  it("says an extension switched off after failing as a toast, and its row says so", async () => {
    const { fake, api } = await opened();
    await vi.waitFor(() => expect(api.onExtensionsChanged).toHaveBeenCalled());
    fake.extensions([extensionFixture({ on: false, off: "failures" })], {
      code: "switched_off",
      extension: "dead-links",
    });
    expect(await screen.findByText("Switched off after 3 failures")).toBeTruthy();
    const { notice } = await import("../notice");
    await vi.waitFor(() =>
      expect(notice.value).toEqual({ kind: "extensionOff", id: "dead-links", name: "Dead links" }),
    );
    const { sentence } = await import("./Notice");
    expect(sentence({ kind: "extensionOff", id: "dead-links", name: "Dead links" })).toBe(
      "Dead links was switched off after 3 failures",
    );
  });
});
