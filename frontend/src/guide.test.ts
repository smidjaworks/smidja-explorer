import { beforeEach, describe, expect, it, vi } from "vitest";
import type { GuideArticle, GuideHit } from "./api";

const entry = (id: string): { id: string; title: string } => ({ id, title: id });

function articleOf(id: string, query: string): GuideArticle {
  return {
    id,
    chapter: "Getting started",
    title: id,
    titleMarks: [],
    lead: "",
    leadMarks: [],
    version: "0.1.0",
    minutes: 3,
    blocks: [],
    sections: [],
    prev: entry(""),
    next: entry(""),
    matches: query ? 3 : 0,
  };
}

const hits: GuideHit[] = [
  { id: "guide.undo", title: "Undo and redo", section: "undo", sectionTitle: "Undo", matches: 6 },
  { id: "guide.keyboard", title: "Keyboard", section: "", sectionTitle: "", matches: 1 },
];

vi.mock("./api", async () => ({
  ...(await (await import("./test/fakeApi")).fakeApi()),
  guideContents: vi.fn(() =>
    Promise.resolve({
      version: "0.1.0",
      chapters: [{ title: "Getting started", articles: [entry("guide.window"), entry("guide.views")] }],
    }),
  ),
  guideArticle: vi.fn((_lang: string, id: string, query: string) =>
    id === "guide.nothing"
      ? Promise.reject(new Error("no", { cause: { code: "not_found", message: "no" } }))
      : Promise.resolve(articleOf(id, query)),
  ),
  searchGuide: vi.fn(() => Promise.resolve(hits)),
}));

const g = await import("./guide");
const settle = (): Promise<void> => new Promise((r) => setTimeout(r, 0));

describe("the Guide tab's state (boards 139 and 141)", () => {
  beforeEach(async () => {
    g.at.value = { id: "guide.window" };
    await g.open();
  });

  it("goes to an article and back and forward through what was read", async () => {
    g.go({ id: "guide.views" });
    await settle();
    expect(g.article.value?.id).toBe("guide.views");
    g.step("back");
    await settle();
    expect(g.article.value?.id).toBe("guide.window");
    g.step("forward");
    await settle();
    expect(g.at.value.id).toBe("guide.views");
  });

  it("steps to the next article in the contents with Down", async () => {
    g.go({ id: "guide.window" });
    await settle();
    g.stepArticle(1);
    await settle();
    expect(g.at.value.id).toBe("guide.views");
  });

  it("searches, opens a result with its matches marked, steps through them round, and clears", async () => {
    await g.search("ctrl+z");
    expect(g.hits.value).toEqual(hits);
    g.openHit(0);
    await settle();
    expect(g.article.value?.matches).toBe(3);
    g.stepMatch(-1);
    expect(g.match.value).toBe(2);
    g.clearSearch();
    await settle();
    expect(g.hits.value).toBeNull();
    expect(g.article.value?.matches).toBe(0);
  });

  it("says an article is not in this version's guide", async () => {
    g.go({ id: "guide.nothing" });
    await settle();
    expect(g.missing.value).toBe(true);
    expect(g.article.value).toBeNull();
  });
});
