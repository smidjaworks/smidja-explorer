// F6 and Shift+F6 round the folder tree, the files and the toolbar, over
// the classes the browser's views give them.

import { afterEach, describe, expect, it } from "vitest";
import { cycle, nextPane, paneOf, stopIn } from "./panes";

/** The browser's three parts as the views draw them: two trees, the second holding the open folder. */
function drawn(address = true): void {
  document.body.innerHTML = `
    <header class="toolbar">
      <button disabled>Back</button>
      ${address ? '<form class="toolbar__address"><input aria-label="Folder path"></form>' : ""}
      <button>Settings</button>
    </header>
    <nav class="sidebar">
      <div role="tree"><button role="treeitem" tabindex="0">Library</button></div>
      <div role="tree">
        <button role="treeitem" tabindex="-1">C:</button>
        <button role="treeitem" tabindex="0" aria-current="page">set 000</button>
      </div>
    </nav>
    <main class="main"><div class="files"><div tabindex="0" aria-label="Files"></div></div></main>`;
}

const focused = (): string =>
  document.activeElement?.getAttribute("aria-label") ?? document.activeElement?.textContent ?? "";

afterEach(() => {
  document.body.innerHTML = "";
});

describe("F6 between the parts of the browser", () => {
  it("lands on the open folder's row, the files, then the address field", () => {
    drawn();
    expect(stopIn("tree")?.textContent).toBe("set 000");
    expect(stopIn("files")?.getAttribute("aria-label")).toBe("Files");
    expect(stopIn("toolbar")?.getAttribute("aria-label")).toBe("Folder path");
  });

  it("goes round tree, files, toolbar, and back with Shift", () => {
    drawn();
    cycle(1);
    expect(focused()).toBe("set 000");
    cycle(1);
    expect(focused()).toBe("Files");
    cycle(1);
    expect(focused()).toBe("Folder path");
    cycle(1);
    expect(focused()).toBe("set 000");
    cycle(-1);
    expect(focused()).toBe("Folder path");
    expect(paneOf(document.activeElement)).toBe("toolbar");
  });

  it("takes the toolbar's first usable control over a collection, which has no address", () => {
    drawn(false);
    expect(stopIn("toolbar")?.textContent).toBe("Settings");
  });

  it("passes over a part with nowhere to land", () => {
    drawn();
    document.querySelector(".files")?.remove();
    expect(nextPane("tree", 1)).toBe("toolbar");
  });
});
