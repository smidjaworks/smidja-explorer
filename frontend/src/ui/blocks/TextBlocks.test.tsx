import { fireEvent, screen } from "@testing-library/preact";
import { describe, expect, it } from "vitest";
import { drawBlocks, testHost, themeClasses } from "../../test/blockhost";
import type { Block } from "./types";

describe("heading", () => {
  it("is drawn at the place's level: 3 and 4 in the viewer, 2 and 3 in a tab, with its count", () => {
    const blocks: Block[] = [
      { type: "heading", text: "Possible sources", count: "2" },
      { type: "heading", text: "Other", level: 2 },
    ];
    const { container, unmount } = drawBlocks(blocks);
    expect(screen.getByRole("heading", { level: 3 }).textContent).toContain("Possible sources");
    expect(container.querySelector(".ap-heading")?.textContent).toContain("2");
    expect(screen.getByRole("heading", { level: 4 }).textContent).toContain("Other");
    unmount();
    drawBlocks(blocks, testHost("tab"));
    expect(screen.getByRole("heading", { level: 2 }).textContent).toContain("Possible sources");
    expect(screen.getByRole("heading", { level: 3 }).textContent).toContain("Other");
  });

  it("draws with the system's classes in both themes", () => {
    const seen = themeClasses([{ type: "heading", text: "Sources" }]);
    expect(seen.paper).toEqual(seen.graphite);
    expect(seen.paper).toContain("ap-heading");
    expect(seen.inlineColour).toBe(false);
  });
});

describe("text", () => {
  it("keeps plain text as it is, markup and all, in reading type in a tab and mute when asked", () => {
    const { container } = drawBlocks(
      [{ type: "text", text: "<b>not bold</b>\nnext line", muted: true }],
      testHost("tab"),
    );
    const p = container.querySelector("p.ap-prose");
    expect(p?.textContent).toBe("<b>not bold</b>\nnext line");
    expect(p?.querySelector("b")).toBeNull();
    expect(p?.classList.contains("ap-prose--reading")).toBe(true);
    expect(p?.classList.contains("ap-prose--muted")).toBe(true);
  });

  it("draws the Markdown tree as elements; a link opens in the browser, another scheme stays text", () => {
    const host = testHost();
    const { container } = drawBlocks(
      [
        {
          type: "text",
          markdown: true,
          text: "…",
          tree: [
            {
              kind: "paragraph",
              children: [
                { kind: "text", text: "Found on " },
                { kind: "strong", children: [{ kind: "text", text: "pixiv" }] },
              ],
            },
            {
              kind: "bullets",
              children: [
                { kind: "item", children: [{ kind: "code", text: "91 %" }] },
                {
                  kind: "item",
                  children: [
                    {
                      kind: "link",
                      href: "https://www.pixiv.net/artworks/1",
                      children: [{ kind: "text", text: "See the post" }],
                    },
                  ],
                },
                {
                  kind: "item",
                  children: [
                    {
                      kind: "link",
                      href: "javascript:alert(1)",
                      children: [{ kind: "em", children: [{ kind: "text", text: "no" }] }],
                    },
                  ],
                },
              ],
            },
          ],
        },
      ],
      host,
    );
    expect(container.querySelector("strong")?.textContent).toBe("pixiv");
    expect(container.querySelectorAll("ul > li")).toHaveLength(3);
    expect(container.querySelector("code.ap-mono")?.textContent).toBe("91 %");
    expect(container.querySelectorAll("a")).toHaveLength(1);
    expect(container.querySelector("em")?.textContent).toBe("no");
    const link = screen.getByRole("link", { name: "See the post" });
    expect(link.getAttribute("title")).toBe("Opens https://www.pixiv.net/artworks/1 in your browser");
    fireEvent.click(link);
    expect(host.openLink).toHaveBeenCalledWith("https://www.pixiv.net/artworks/1");
    // A middle click opens it in the browser too, never in the app's window.
    expect(fireEvent(link, new MouseEvent("auxclick", { bubbles: true, cancelable: true, button: 1 }))).toBe(false);
    expect(host.openLink).toHaveBeenCalledTimes(2);
  });

  it("is the same in both themes", () => {
    const seen = themeClasses([{ type: "text", text: "Hello" }]);
    expect(seen.paper).toEqual(seen.graphite);
    expect(seen.paper).toContain("ap-prose");
    expect(seen.inlineColour).toBe(false);
  });
});

describe("snippet", () => {
  it("shows the text whole under its label and copies it through the app", () => {
    const host = testHost();
    drawBlocks([{ type: "snippet", label: "Post address", text: "https://www.pixiv.net/artworks/9789035" }], host);
    expect(screen.getByLabelText("Post address").textContent).toBe("https://www.pixiv.net/artworks/9789035");
    fireEvent.click(screen.getByRole("button", { name: "Copy" }));
    expect(host.copy).toHaveBeenCalledWith("https://www.pixiv.net/artworks/9789035");
    expect(screen.getByRole("button").textContent).toContain("Copied");
  });

  it("is the same in both themes", () => {
    const seen = themeClasses([{ type: "snippet", text: "abc" }]);
    expect(seen.paper).toEqual(seen.graphite);
    expect(seen.paper).toContain("ap-snippet");
  });
});
