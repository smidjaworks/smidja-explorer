import { describe, expect, it } from "vitest";
import type { Block } from "./types";
import { allBlocks, formsOf } from "./walk";

const form = (id: string): Block => ({ type: "form", id, fields: [{ kind: "text", name: "n", label: "N" }] });

describe("the walk over a view's blocks", () => {
  const view: Block[] = [
    form("a"),
    { type: "section", id: "s", title: "S", blocks: [{ type: "card", title: "C", blocks: [form("b")] }, form("c")] },
  ];

  it("goes through sections and cards in order, a group before what it holds", () => {
    expect(allBlocks(view).map((b) => b.type)).toEqual(["form", "section", "card", "form", "form"]);
    expect(formsOf(view).map((f) => f.id)).toEqual(["a", "b", "c"]);
  });
});
