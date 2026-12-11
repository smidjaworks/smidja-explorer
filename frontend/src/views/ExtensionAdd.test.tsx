// Adding an extension without typing its path (boards 189, 3, and 205):
// Choose… beside Add's field asks with the system's dialog, faked here (no
// system dialog opens in a test); one extension dragged in from Explorer
// marks the window with its veil, and let go opens Add's review in
// Settings › Extensions, a second waiting behind the first.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { controlsOf } from "../test/fakeApi";
import { openSettingsAt, startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

async function opened() {
  const { api } = await startedApp();
  const fake = controlsOf(api);
  fake.extensions([]);
  await import("../extensions");
  await import("../extensiondrop");
  const live = await import("../live");
  live.partOf("extensions")?.listen?.();
  live.partOf("extensiondrop")?.listen?.();
  const set = await openSettingsAt();
  set.goTo("extensions");
  return { api, fake };
}

describe("Add's Choose…", () => {
  it("fills the file's field from the system's dialog, and Review adds what it names", async () => {
    const { api } = await opened();
    vi.mocked(api.chooseExtensionFile).mockResolvedValueOnce("D:\\Downloads\\dead-links.smidja-extension");
    fireEvent.click(await screen.findByRole("button", { name: "From a file…" }));
    const add = await screen.findByRole("dialog", { name: "Add an extension from a file" });
    fireEvent.click(within(add).getByRole("button", { name: "Choose…" }));
    const field = within(add).getByRole("textbox", { name: "File" });
    await vi.waitFor(() => expect(field).toHaveProperty("value", "D:\\Downloads\\dead-links.smidja-extension"));
    expect(api.chooseExtensionFile).toHaveBeenCalledWith("Add an extension", "Extension packages (*.smidja-extension)");
    fireEvent.click(within(add).getByRole("button", { name: "Review" }));
    expect(await screen.findByRole("dialog", { name: "Install Dead links?" })).toBeTruthy();
    expect(api.addExtensionFile).toHaveBeenCalledWith("D:\\Downloads\\dead-links.smidja-extension");
  });

  it("reviews a file below the least level with Install off and why, and adds nothing (board 211)", async () => {
    const { api } = await opened();
    const { startAdd, typeAdd } = await import("../extensions");
    const below = await api.reviewExtensionFile("D:\\own-tagger.smidja-extension");
    vi.mocked(api.reviewExtensionFile).mockResolvedValueOnce({
      ...below,
      level: "unsigned",
      minLevel: "signed",
      about: { en: "Tags my own way." },
      newPermissions: ["tags.add"],
    });
    startAdd("file");
    typeAdd("D:\\own-tagger.smidja-extension");
    const add = await screen.findByRole("dialog", { name: "Add an extension from a file" });
    fireEvent.click(within(add).getByRole("button", { name: "Review" }));
    const review = await screen.findByRole("dialog", { name: "Install Dead links?" });
    expect(within(review).getByText("Tags my own way.")).toBeTruthy();
    expect(within(review).getByText(/is Not signed/)).toBeTruthy();
    expect(within(review).getByRole("button", { name: "Install" })).toHaveProperty("disabled", true);
    expect(api.addExtensionFile).not.toHaveBeenCalled();
  });

  it("asks for a folder with the folder dialog, and a cancel leaves the field", async () => {
    const { api } = await opened();
    const { startAdd } = await import("../extensions");
    startAdd("folder", "J:\\ext");
    const add = await screen.findByRole("dialog", { name: "Add an extension from a folder" });
    fireEvent.click(within(add).getByRole("button", { name: "Choose…" }));
    await vi.waitFor(() => expect(api.chooseExtensionFolder).toHaveBeenCalledWith("Add an extension from a folder"));
    expect(within(add).getByRole("textbox", { name: "Folder" })).toHaveProperty("value", "J:\\ext");
  });
});

describe("an extension dropped on the window", () => {
  it("opens Add's review in Settings › Extensions; a second waits until the first is done", async () => {
    const { api, fake } = await opened();
    fake.extensionDropped({ path: "D:\\Downloads\\dead-links.smidja-extension", way: "file" });
    const review = await screen.findByRole("dialog", { name: "Install Dead links?" });
    expect(api.addExtensionFile).toHaveBeenCalledWith("D:\\Downloads\\dead-links.smidja-extension");
    fake.extensionDropped({ path: "J:\\ext\\wayback", way: "folder" });
    expect(api.addExtensionFolder).not.toHaveBeenCalled();
    fireEvent.click(within(review).getByRole("button", { name: "Cancel" }));
    await vi.waitFor(() => expect(api.addExtensionFolder).toHaveBeenCalledWith("J:\\ext\\wayback"));
  });

  it("marks the whole window as its drop target only while one extension is held over it", async () => {
    await startedApp();
    const drop = await import("../extensiondrop");
    const { DropTarget } = await import("../ui");
    const Frame = () => (
      <DropTarget class="frame" files={drop.windowDrop()} veil="Add extension">
        <span>tabs</span>
      </DropTarget>
    );
    render(<Frame />);
    const frame = screen.getByText("tabs").parentElement;
    expect(frame?.hasAttribute("data-drop-extension")).toBe(false);
    drop.hold("file");
    await vi.waitFor(() => expect(frame?.getAttribute("data-drop-extension")).toBe("1"));
    expect(frame?.hasAttribute("data-file-drop-target")).toBe(true);
    drop.hold("");
    await vi.waitFor(() => expect(frame?.hasAttribute("data-drop-extension")).toBe(false));
  });
});
