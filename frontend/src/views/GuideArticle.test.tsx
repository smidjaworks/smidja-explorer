// The article in the Guide tab (boards 139 to 141): its foot walks the
// contents, and the strip over it the words a search found.

import { fireEvent, render, screen } from "@testing-library/preact";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { GuideArticle as Read } from "../api";
import * as g from "../guide";
import { GuideArticle } from "./GuideArticle";

vi.mock("../api", async () => ({
  ...(await (await import("../test/fakeApi")).fakeApi()),
  guideArticle: vi.fn(() => new Promise(() => undefined)), // being read
}));

const nowhere = { id: "", title: "" };

/** An article of the guide with 3 matches, between two others. */
const read = (over: Partial<Read> = {}): Read => ({
  id: "guide.tags",
  chapter: "Tags",
  title: "The tags",
  titleMarks: null,
  lead: "What a tag is.",
  leadMarks: null,
  version: "0.1.0",
  minutes: 2,
  blocks: [],
  sections: null,
  prev: { id: "guide.window", title: "The window" },
  next: { id: "guide.search", title: "Search" },
  matches: 3,
  ...over,
});

describe("GuideArticle", () => {
  beforeEach(() => {
    g.query.value = "";
    g.match.value = 0;
  });

  it("goes to the article before and after from its foot, and has no side past an end", () => {
    const { rerender } = render(<GuideArticle article={read()} />);
    fireEvent.click(screen.getByText("Search"));
    expect(g.at.value.id).toBe("guide.search");
    fireEvent.click(screen.getByText("The window"));
    expect(g.at.value.id).toBe("guide.window");
    rerender(<GuideArticle article={read({ prev: nowhere })} />);
    expect(screen.queryByText("The window")).toBeNull();
    expect(screen.getByText("Search")).toBeTruthy();
  });

  it("counts the matches only while a search is on, and steps through them, round at the end", () => {
    const article = read();
    g.article.value = article;
    const { rerender } = render(<GuideArticle article={article} />);
    expect(screen.queryByText(/matches in this article/)).toBeNull();
    g.query.value = "tag";
    rerender(<GuideArticle article={article} />);
    expect(screen.getByText("1 of 3 matches in this article")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Next match" }));
    expect(g.match.value).toBe(1);
    fireEvent.click(screen.getByRole("button", { name: "Previous match" }));
    fireEvent.click(screen.getByRole("button", { name: "Previous match" }));
    expect(g.match.value).toBe(2);
  });
});
