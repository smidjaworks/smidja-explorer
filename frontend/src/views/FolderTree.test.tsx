// The folder tree as the keyboard and a screen reader have it (UX review
// B4): one tab stop, the arrows, Home, End and typing a name, and each row
// a treeitem that says its level and whether it is unfolded. Over a fake
// disk: C: > Users > me > Pictures, Downloads; D:.

import { fireEvent, render, within } from "@testing-library/preact";
import { describe, expect, it, vi } from "vitest";
import { startedApp } from "../test/app";
import { layoutEachTest } from "../test/layout";

vi.mock("../api", async () => (await import("../test/fakeApi")).fakeApi());

layoutEachTest();

/** The tree under C: and D:, nothing unfolded, nothing open in it. */
async function drawn() {
  const st = await startedApp();
  const tree = await import("../treeState");
  const { FolderTree } = await import("./FolderTree");
  const roots = [await st.api.openDir(1).then((l) => l.dir), await st.api.openDir(9).then((l) => l.dir)];
  tree.expanded.value = new Set();
  st.s.location.value = null;
  const box = render(<FolderTree roots={roots} />).container;
  if (!(box instanceof HTMLElement)) throw new Error("the tree is not drawn in an HTML element");
  return { ...st, tree, inTree: within(box) };
}

const press = (el: HTMLElement, key: string): boolean => fireEvent.keyDown(el, { key });

describe("the folder tree to the keyboard", () => {
  it("is a tree of treeitems with one tab stop, each saying its level and whether it is unfolded", async () => {
    const { inTree } = await drawn();
    expect(inTree.getByRole("tree", { name: "Folders" })).toBeDefined();
    const c = inTree.getByRole("treeitem", { name: "C:" });
    expect(c.getAttribute("aria-level")).toBe("1");
    expect(c.getAttribute("aria-expanded")).toBe("false");
    expect(c.tabIndex).toBe(0);
    expect(inTree.getByRole("treeitem", { name: "D:" }).tabIndex).toBe(-1);
    expect(inTree.queryAllByRole("button")).toHaveLength(0); // the expander is no second tab stop
  });

  it("unfolds with Right, goes in with Right again, folds with Left and goes up with Left", async () => {
    const { inTree, tree } = await drawn();
    const c = inTree.getByRole("treeitem", { name: "C:" });
    c.focus();
    press(c, "ArrowRight");
    expect(tree.expanded.value.has(1)).toBe(true);
    const users = await inTree.findByRole("treeitem", { name: "Users" });
    expect(c.getAttribute("aria-expanded")).toBe("true");
    expect(users.getAttribute("aria-level")).toBe("2");
    press(c, "ArrowRight");
    expect(document.activeElement).toBe(users);
    await vi.waitFor(() => expect(users.tabIndex).toBe(0));
    expect(c.tabIndex).toBe(-1);
    press(users, "ArrowLeft");
    expect(document.activeElement).toBe(c);
    press(c, "ArrowLeft");
    expect(tree.expanded.value.has(1)).toBe(false);
  });

  it("moves with the arrows, Home and End, and to a name typed", async () => {
    const { inTree, tree } = await drawn();
    tree.toggle(1);
    const users = await inTree.findByRole("treeitem", { name: "Users" });
    const c = inTree.getByRole("treeitem", { name: "C:" });
    const d = inTree.getByRole("treeitem", { name: "D:" });
    c.focus();
    press(c, "ArrowDown");
    expect(document.activeElement).toBe(users);
    press(users, "End");
    expect(document.activeElement).toBe(d);
    press(d, "Home");
    expect(document.activeElement).toBe(c);
    expect(press(c, "u")).toBe(false); // taken: no command of the browser runs on it
    expect(document.activeElement).toBe(users);
  });
});
