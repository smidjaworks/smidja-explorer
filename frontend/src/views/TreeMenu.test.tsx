// The menu on a folder of the tree (board 26), over a fake API.

import { fireEvent, render, screen } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import type { DirNode } from "../api";
import { startedApp } from "../test/app";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

const node = (over: Partial<DirNode>): DirNode => ({
  canBeLibrary: true,
  excluded: false,
  id: 7,
  parent: 3,
  name: "Hands",
  path: "C:\\Art\\Hands",
  hasChildren: false,
  library: true,
  denied: false,
  modifiedMs: 0,
  unreachable: "",
  files: 0,
  counted: false,
  ...over,
});

/** The menu open on a folder, with C:\Art as the one library folder. */
async function opened(on: DirNode) {
  const { api } = await startedApp();
  const lib = await import("../library");
  const tm = await import("../treemenu");
  const { TreeMenu } = await import("./TreeMenu");
  lib.folders.value = [{ id: 1, path: "C:\\Art", files: 0, state: "watching", scanned: 0 }];
  render(<TreeMenu />);
  tm.open({ node: on }, { x: 10, y: 10 });
  await screen.findByRole("menu");
  return { api, tm };
}

describe("TreeMenu", () => {
  it("leaves a folder inside a library folder out, and cannot take it off the list", async () => {
    const { api, tm } = await opened(node({}));
    expect(screen.getByRole("menuitem", { name: "Remove from library folders" }).hasAttribute("disabled")).toBe(true);
    fireEvent.click(screen.getByRole("menuitem", { name: "Exclude from the library" }));
    await vi.waitFor(() => expect(api.excludeDir).toHaveBeenCalledWith("C:\\Art\\Hands"));
    expect(tm.menu.value).toBeNull();
  });

  it("takes a library folder off the list, and cannot leave it out", async () => {
    const { api } = await opened(node({ id: 3, parent: 1, name: "Art", path: "C:\\Art" }));
    expect(screen.getByRole("menuitem", { name: "Exclude from the library" }).hasAttribute("disabled")).toBe(true);
    fireEvent.click(screen.getByRole("menuitem", { name: "Remove from library folders" }));
    await vi.waitFor(() => expect(api.removeLibraryDir).toHaveBeenCalledWith("C:\\Art"));
  });

  it("looks for changes in a library folder by scanning the library", async () => {
    const { api } = await opened(node({}));
    fireEvent.click(screen.getByRole("menuitem", { name: "Look for changes now" }));
    await vi.waitFor(() => expect(api.rescan).toHaveBeenCalled());
  });
});

describe("TreeMenu, the photo tagger (board 48)", () => {
  it("ticks the rule in force on a library folder, and sets another", async () => {
    const { api } = await opened(node({}));
    fireEvent.click(screen.getByRole("menuitem", { name: "Photo tagger" }));
    const found = await screen.findByRole("menuitemradio", { name: "As found: by the photo score" });
    expect(found.getAttribute("aria-checked")).toBe("true");
    expect(screen.getByRole("menuitemradio", { name: "Always" }).getAttribute("aria-checked")).toBe("false");
    fireEvent.click(screen.getByRole("menuitemradio", { name: "Always" }));
    await vi.waitFor(() => expect(api.setRoleRule).toHaveBeenCalledWith([7], "tagger:image:photo", "always"));
  });

  it("is not offered on a folder outside the library", async () => {
    await opened(node({ library: false }));
    expect(screen.queryByRole("menuitem", { name: "Photo tagger" })).toBeNull();
  });
});
