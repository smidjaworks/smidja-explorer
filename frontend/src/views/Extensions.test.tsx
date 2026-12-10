// Settings › Extensions (boards 189 to 194), over a fake API: the empty
// list's Add from a file, Add from a folder and its review, the filters,
// the page with its permissions and Remove, the switch for all, and the
// toast of an extension switched off after failing.

import { fireEvent, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf, rejection } from "../test/fakeApi";
import { openSettingsAt, startedApp } from "../test/app";
import { extensionFixture, noRun } from "../test/fakeExtensions";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

async function opened(list = [extensionFixture()]) {
  const { api } = await startedApp();
  const fake = controlsOf(api);
  fake.extensions(list);
  await import("../extensions");
  (await import("../live")).partOf("extensions")?.listen?.(); // as app.tsx starts it, once for the app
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
    expect(api.agreeExtension).toHaveBeenCalledWith("dead-links", ["file.facts", "tags.add", "ui.command"]);
    const { notice } = await import("../notice");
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
    await vi.waitFor(() => expect(api.grantExtension).toHaveBeenCalledWith("dead-links", ["file.facts", "tags.add"]));
    expect(await screen.findByText("Timed out")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Remove…" }));
    const remove = await screen.findByRole("dialog", { name: "Remove Dead links?" });
    fireEvent.click(within(remove).getByRole("checkbox", { name: "Also remove what it found" }));
    fireEvent.click(within(remove).getByRole("button", { name: "Remove" }));
    await vi.waitFor(() => expect(api.removeExtension).toHaveBeenCalledWith("dead-links", true));
  });

  it("sends ticks made at once as one Grant, each from the last one wanted", async () => {
    const { api } = await opened();
    await screen.findByRole("grid", { name: "Installed extensions" });
    const x = await import("../extensions");
    const e = x.byId("dead-links")!;
    void x.grantOne(e, "tags.add", true);
    void x.grantOne(e, "ui.command", true);
    await x.grantOne(e, "file.sources", true);
    expect(api.grantExtension).toHaveBeenCalledTimes(1);
    expect(api.grantExtension).toHaveBeenCalledWith("dead-links", [
      "file.facts",
      "tags.add",
      "ui.command",
      "file.sources",
    ]);
    await x.grantOne(x.byId("dead-links")!, "tags.add", false);
    expect(api.grantExtension).toHaveBeenLastCalledWith("dead-links", ["file.facts", "ui.command", "file.sources"]);
  });

  it("opens a page by a click, not by the arrow keys", async () => {
    await opened([extensionFixture(), extensionFixture({ id: "wayback", name: { en: "Wayback" } })]);
    const table = await screen.findByRole("grid", { name: "Installed extensions" });
    const row = within(table).getByText("Dead links").closest("[data-row]")!;
    fireEvent.keyDown(row, { key: "ArrowDown" });
    fireEvent.keyDown(row, { key: "End" });
    expect(screen.queryByRole("heading", { level: 1, name: /Wayback/ })).toBeNull();
    fireEvent.click(within(table).getByText("Wayback"));
    expect(await screen.findByRole("heading", { level: 1, name: /Wayback/ })).toBeTruthy();
  });

  it("keeps the permissions to read while it awaits the review, which agrees to them", async () => {
    const { api } = await opened([extensionFixture({ on: false, off: "changed" })]);
    fireEvent.click(await screen.findByText("Dead links"));
    await screen.findByRole("heading", { level: 1, name: /Dead links/ });
    expect(screen.queryByRole("checkbox", { name: "Add tags" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Review" }));
    const review = await screen.findByRole("dialog");
    fireEvent.click(within(review).getByRole("checkbox", { name: "Add tags" }));
    fireEvent.click(within(review).getByRole("button", { name: "Agree" }));
    await vi.waitFor(() => expect(api.agreeExtension).toHaveBeenCalled());
    expect(api.grantExtension).not.toHaveBeenCalled();
  });

  it("keeps Switch on after off, and switches nothing on, while the runtime is not ready", async () => {
    const run = { ...noRun, runtime: "node", status: "missing", command: "node x.js", agreed: "" };
    const { api } = await opened([extensionFixture({ on: true, run })]);
    vi.mocked(api.checkExtensionRun).mockResolvedValue(run);
    const x = await import("../extensions");
    await x.startReview(x.byId("dead-links")!);
    const review = await screen.findByRole("dialog");
    const sw = within(review).getByRole("switch", { name: /Switch on/ });
    expect(sw.getAttribute("aria-checked")).toBe("false");
    x.setSwitchOn(true);
    fireEvent.click(within(review).getByRole("button", { name: "Agree" }));
    await vi.waitFor(() => expect(api.agreeExtension).toHaveBeenCalled());
    expect(api.switchExtension).not.toHaveBeenCalled();
  });

  it("drops the calls of a page left before they came", async () => {
    const { api } = await opened([extensionFixture(), extensionFixture({ id: "wayback", name: { en: "Wayback" } })]);
    await screen.findByRole("grid", { name: "Installed extensions" });
    let answer: (calls: never[]) => void = () => undefined;
    vi.mocked(api.extensionCalls).mockImplementationOnce(() => new Promise((done) => (answer = done)));
    const x = await import("../extensions");
    x.open("dead-links");
    x.open("wayback");
    await vi.waitFor(() => expect(x.calls.value.length).toBeGreaterThan(0));
    answer([]);
    await Promise.resolve();
    expect(x.calls.value.length).toBeGreaterThan(0);
  });

  it("says Chosen folders with none ticked still sees every folder, and follows the events once", async () => {
    const { api } = await opened();
    fireEvent.click(await screen.findByText("Dead links"));
    fireEvent.click(await screen.findByRole("radio", { name: "Chosen folders" }));
    expect(await screen.findByText("Until a folder is ticked, it sees every library folder.")).toBeTruthy();
    expect(api.scopeExtension).not.toHaveBeenCalled();
    expect(api.onExtensionsChanged).toHaveBeenCalledTimes(1);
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

  it("keeps the last folder ticked however fast the folders are unticked, and shows them as wanted meanwhile", async () => {
    const { api } = await opened([extensionFixture({ scope: [1, 2] })]);
    await screen.findByRole("grid", { name: "Installed extensions" });
    const x = await import("../extensions");
    const e = x.byId("dead-links")!;
    void x.scopeFolder(e, 1, false);
    expect(x.scopeNow(e)).toEqual([2]);
    await x.scopeFolder(e, 2, false);
    expect(api.scopeExtension).toHaveBeenCalledTimes(1);
    expect(api.scopeExtension).toHaveBeenCalledWith("dead-links", [2]);
  });

  it("ticks a box back when it is clicked again while its change is on its way", async () => {
    const { api } = await opened();
    let answer: () => void = () => undefined;
    vi.mocked(api.grantExtension).mockImplementationOnce(() => new Promise<void>((done) => (answer = done)));
    fireEvent.click(await screen.findByText("Dead links"));
    const box = await screen.findByRole("checkbox", { name: "Add tags" });
    fireEvent.click(box);
    await vi.waitFor(() => expect(box).toHaveProperty("checked", true));
    fireEvent.click(box);
    answer();
    await vi.waitFor(() => expect(api.grantExtension).toHaveBeenLastCalledWith("dead-links", ["file.facts"]));
  });

  it("says the calls could not be read on the page, and leaves the list's own failure alone", async () => {
    const { api } = await opened();
    await screen.findByRole("grid", { name: "Installed extensions" });
    const x = await import("../extensions");
    vi.mocked(api.extensionList).mockRejectedValueOnce(rejection("internal", ""));
    await x.load();
    expect(x.failed.value).not.toBeNull();
    vi.mocked(api.extensionCalls).mockRejectedValueOnce(rejection("internal", ""));
    x.open("dead-links");
    expect(await screen.findByText("Its calls could not be read")).toBeTruthy();
    await x.readCalls();
    expect(x.callsFailed.value).toBeNull();
    expect(x.failed.value).not.toBeNull();
  });

  it("takes an add back when Add is cancelled while it runs, and opens no review", async () => {
    const { api } = await opened([]);
    const x = await import("../extensions");
    let answer: (e: ReturnType<typeof extensionFixture>) => void = () => undefined;
    vi.mocked(api.addExtensionFolder).mockImplementationOnce(() => new Promise((done) => (answer = done)));
    x.startAdd("folder", "J:\\ext\\dead-links");
    const adding = x.confirmAdd();
    x.closeDialog();
    answer(extensionFixture({ on: false, off: "owner" }));
    await adding;
    expect(api.removeExtension).toHaveBeenCalledWith("dead-links", true);
    expect(x.dialog.value).toBeNull();
  });

  it("greys Switch off in a row's menu while all extensions are off, as the page's switch", async () => {
    const { api } = await opened();
    const x = await import("../extensions");
    await x.switchAll(false);
    await x.load();
    const table = await screen.findByRole("grid", { name: "Installed extensions" });
    fireEvent.contextMenu(within(table).getByText("Dead links"));
    const item = await screen.findByRole("menuitem", { name: "Switch off" });
    expect(item).toHaveProperty("disabled", true);
    fireEvent.click(item);
    expect(api.switchExtension).not.toHaveBeenCalled();
  });

  it("keeps a refusal shown when a copy goes well", async () => {
    const { api } = await opened();
    await screen.findByRole("grid", { name: "Installed extensions" });
    const x = await import("../extensions");
    vi.mocked(api.switchExtension).mockRejectedValueOnce(rejection("internal", ""));
    await x.switchOne("dead-links", false);
    expect(x.refused.value).not.toBeNull();
    await x.copy("npm install");
    expect(x.refused.value).not.toBeNull();
  });

  it("leaves a dialog opened while a review checked the runtime, and closes a review of one gone", async () => {
    const { api } = await opened([extensionFixture({ run: { ...noRun, runtime: "node", command: "node a.js" } })]);
    await screen.findByRole("grid", { name: "Installed extensions" });
    const x = await import("../extensions");
    let checked: (r: typeof noRun) => void = () => undefined;
    vi.mocked(api.checkExtensionRun).mockImplementationOnce(() => new Promise((done) => (checked = done)));
    const reviewing = x.startReview(x.byId("dead-links")!);
    x.startRemove("dead-links");
    checked(noRun);
    await reviewing;
    expect(x.dialog.value?.kind).toBe("remove");
    await x.startReview(x.byId("dead-links")!);
    expect(x.dialog.value?.kind).toBe("review");
    await api.removeExtension("dead-links", false);
    await x.load();
    await vi.waitFor(() => expect(x.dialog.value).toBeNull());
  });

  it("opens no review for an add whose dialog was cancelled and opened again meanwhile", async () => {
    const { api } = await opened([]);
    const x = await import("../extensions");
    let answer: (e: ReturnType<typeof extensionFixture>) => void = () => undefined;
    vi.mocked(api.addExtensionFolder).mockImplementationOnce(() => new Promise((done) => (answer = done)));
    x.startAdd("folder", "J:\\ext\\dead-links");
    const adding = x.confirmAdd();
    x.closeDialog();
    x.startAdd("address");
    answer(extensionFixture({ on: false, off: "owner" }));
    await adding;
    expect(api.removeExtension).toHaveBeenCalledWith("dead-links", true);
    expect(x.dialog.value?.kind).toBe("add");
  });

  it("shows a toast's switch refused as the window's problem", async () => {
    const { api } = await opened();
    const problem = await import("../problem");
    vi.mocked(api.switchExtension).mockRejectedValueOnce(rejection("internal", ""));
    const { run } = await import("./Notice");
    run({ id: "switchOnExtension", extension: "dead-links" });
    await vi.waitFor(() => expect(problem.problem.value).not.toBeNull());
  });
});
