import { fireEvent, screen } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { drawBlocks, testHost, themeClasses } from "../../test/blockhost";
import type { Block } from "./types";

describe("fields", () => {
  it("draws labels and values, mono when asked, a link to the browser and Copy", () => {
    const host = testHost();
    const { container } = drawBlocks(
      [
        {
          type: "fields",
          items: [
            { label: "Artist", value: "example_artist" },
            { label: "Post", value: "9789035", mono: true, copy: true, link: "https://www.pixiv.net/artworks/9789035" },
          ],
        },
      ],
      host,
    );
    expect(container.querySelectorAll("dt")).toHaveLength(2);
    expect(container.textContent).toContain("example_artist");
    fireEvent.click(screen.getByRole("link", { name: "9789035" }));
    expect(host.openLink).toHaveBeenCalledWith("https://www.pixiv.net/artworks/9789035");
    fireEvent.click(screen.getByRole("button", { name: "Copy" }));
    expect(host.copy).toHaveBeenCalledWith("9789035");
  });

  it("is the same in both themes", () => {
    const seen = themeClasses([{ type: "fields", items: [{ label: "A", value: "b" }] }]);
    expect(seen.paper).toEqual(seen.graphite);
    expect(seen.paper.some((c) => c.startsWith("ap-props"))).toBe(true);
    expect(seen.inlineColour).toBe(false);
  });
});

describe("facts", () => {
  it("draws each fact with its note and tone, at most two columns in the viewer", () => {
    const { container } = drawBlocks([
      {
        type: "facts",
        columns: 3,
        items: [
          { label: "Looked up", value: "1,204" },
          { label: "Found", value: "887", note: "74 %" },
          { label: "Failed", value: "12", tone: "warning" },
        ],
      },
    ]);
    expect(container.textContent).toContain("74 %");
    expect(container.querySelector('[class*="--warn"]')?.textContent).toContain("12");
    const grid = container.querySelector<HTMLElement>(".ap-facts");
    expect(grid?.getAttribute("style")).toContain("/ 2");
  });

  it("is the same in both themes", () => {
    const seen = themeClasses([{ type: "facts", items: [{ label: "A", value: "1" }] }]);
    expect(seen.paper).toEqual(seen.graphite);
    expect(seen.paper).toContain("ap-facts");
  });
});

describe("status", () => {
  it("says the state in the tone's colour, the detail in mute, and presses its action", () => {
    const host = testHost();
    const { container } = drawBlocks(
      [
        {
          type: "status",
          tone: "success",
          text: "Signed in",
          detail: "as example_artist",
          action: { id: "out", label: "Sign out" },
        },
      ],
      host,
    );
    expect(container.querySelector(".ap-status--ok")?.textContent).toContain("Signed in");
    expect(container.textContent).toContain("as example_artist");
    fireEvent.click(screen.getByRole("button", { name: "Sign out" }));
    expect(host.press).toHaveBeenCalledWith({ action: "out", values: {}, key: "out" });
  });

  it("draws its action disabled with its why, or busy while it waits, and sends nothing then", () => {
    const host = testHost("tab", { busy: new Set(["retry"]) });
    drawBlocks(
      [
        { type: "status", text: "Offline", action: { id: "out", label: "Sign out", disabled: true, why: "Busy." } },
        { type: "notice", text: "Failed.", action: { id: "retry", label: "Try again" } },
        { type: "empty", title: "Nothing", action: { id: "scan", label: "Scan", disabled: true } },
      ],
      host,
    );
    expect(screen.getByRole("button", { name: /Sign out/ }).getAttribute("aria-disabled")).toBe("true");
    expect(screen.getByRole("button", { name: "Try again" }).getAttribute("aria-busy")).toBe("true");
    expect(screen.getByRole("button", { name: "Scan" })).toHaveProperty("disabled", true);
    fireEvent.click(screen.getByRole("button", { name: /Sign out/ }));
    fireEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(host.press).not.toHaveBeenCalled();
  });

  it("draws info as neutral and is the same in both themes", () => {
    const seen = themeClasses([{ type: "status", text: "Idle" }]);
    expect(seen.paper).toEqual(seen.graphite);
    expect(seen.paper).toContain("ap-status--idle");
  });
});

describe("notice", () => {
  it("draws a warning as a warn Banner and an error as an alert, with its button", () => {
    const host = testHost();
    const { container } = drawBlocks(
      [
        {
          type: "notice",
          tone: "warning",
          text: "The daily limit is reached.",
          action: { id: "limits", label: "See the limits" },
        },
        { type: "notice", tone: "error", text: "The key was refused." },
      ],
      host,
    );
    expect(container.querySelector(".ap-banner--warn")?.textContent).toContain("The daily limit is reached.");
    expect(screen.getByRole("alert").textContent).toContain("The key was refused.");
    fireEvent.click(screen.getByRole("button", { name: "See the limits" }));
    expect(host.press).toHaveBeenCalledWith({ action: "limits", values: {}, key: "limits" });
  });

  it("says the app's own notices in its words, and how many more there were", () => {
    const { container } = drawBlocks([
      { type: "notice", code: "newer", about: "graph" },
      { type: "notice", tone: "info", text: "Third.", more: 2 },
    ]);
    expect(container.textContent).toContain("This extension needs a newer smidja explorer.");
    expect(container.textContent).toContain("Third. And 2 more notices.");
  });

  it("asks first when the action has a confirm, and sends only on the confirm", () => {
    const host = testHost();
    drawBlocks(
      [
        {
          type: "notice",
          text: "Matches kept.",
          action: { id: "forget", label: "Forget", confirm: "Forget the matches?" },
        },
      ],
      host,
    );
    fireEvent.click(screen.getByRole("button", { name: "Forget" }));
    expect(host.press).not.toHaveBeenCalled();
    expect(screen.getByText("Forget the matches?")).toBeTruthy();
    fireEvent.click(screen.getAllByRole("button", { name: "Forget" }).at(-1)!);
    expect(host.press).toHaveBeenCalledWith({ action: "forget", values: {}, key: "forget" });
  });

  it("is the same in both themes", () => {
    const seen = themeClasses([{ type: "notice", tone: "warning", text: "x" }]);
    expect(seen.paper).toEqual(seen.graphite);
    expect(seen.paper).toContain("ap-banner--warn");
  });
});

describe("progress", () => {
  it("draws how far with its words, a plain cancel beside it, busy while it waits", () => {
    const host = testHost("viewer", { busy: new Set(["stop"]) });
    drawBlocks(
      [{ type: "progress", value: 0.42, text: "21 of 50 pictures looked up", cancel: { id: "stop", label: "Stop" } }],
      host,
    );
    const bar = screen.getByRole("progressbar", { name: "21 of 50 pictures looked up" });
    expect(bar.getAttribute("aria-valuenow")).toBe("42");
    const stop = screen.getByRole("button", { name: "Stop" });
    expect(stop.getAttribute("aria-busy")).toBe("true");
    fireEvent.click(stop);
    expect(host.press).not.toHaveBeenCalled();
  });

  it("moves when its length is unknown, named as going, in warn when held", () => {
    const { container } = drawBlocks([{ type: "progress", value: null, tone: "warning" }]);
    const bar = container.querySelector(".ap-progress--going.ap-progress--warn [role=progressbar]");
    expect(bar?.getAttribute("aria-label")).toBe("Working");
    expect(bar?.hasAttribute("aria-valuenow")).toBe(false);
  });

  it("is the same in both themes", () => {
    const seen = themeClasses([{ type: "progress", value: 0.5 }]);
    expect(seen.paper).toEqual(seen.graphite);
    expect(seen.paper).toContain("ap-progress");
  });
});

describe("empty", () => {
  it("is plain in the viewer, raised in a tab, with its icon and its one button", () => {
    const host = testHost();
    const block: Block = {
      type: "empty",
      title: "Not looked up yet",
      text: "Looking up sends the thumbnail.",
      action: { id: "find", label: "Find source", variant: "primary" },
    };
    const { container, unmount } = drawBlocks([block], host);
    expect(container.querySelector(".ap-empty--plain")).not.toBeNull();
    expect(container.querySelector(".ap-icon")).not.toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Find source" }));
    expect(host.press).toHaveBeenCalledWith({ action: "find", values: {}, key: "find" });
    unmount();
    const tab = drawBlocks([block], testHost("tab"));
    expect(tab.container.querySelector(".ap-empty")).not.toBeNull();
    expect(tab.container.querySelector(".ap-empty--plain")).toBeNull();
  });

  it("is the same in both themes", () => {
    const seen = themeClasses([{ type: "empty", title: "Nothing" }]);
    expect(seen.paper).toEqual(seen.graphite);
    expect(seen.paper).toContain("ap-empty--plain");
  });
});
