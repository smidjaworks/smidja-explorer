// "Find images for this tag" (board 27) and how tags are scored (board 38)
// over a fake API: the tab's images, picked and tagged; the refusals; the
// scoring of a tag in words the table and the panel use.

import { describe, expect, it, vi } from "vitest";
import type { Tag } from "./api";
import { freshApi } from "./test/app";
import { fileRow } from "./test/fakeApi";
import { matchesOf, noFaceScoring } from "./test/fakeModels";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

const tag = (id: number, count: number, description = ""): Tag => ({
  id,
  name: `tag ${id}`,
  type: "general",
  series: [],
  characters: 0,
  otherNames: [],
  count,
  suggested: 0,
  description,
  media: "any",
  byFace: false,
  foundByFace: 0,
  builtin: "",
  links: [],
  aliases: [],
});

describe("images for a tag", () => {
  it("finds the images, ticks some, confirms the tag on them as Review does, and drops them from the list", async () => {
    const { api, fake } = await freshApi();
    const rows = [201, 202, 203].map(fileRow);
    const made = await api.addNewTag([], "rim light");
    fake.models.matches.set(made.id, matchesOf(rows, [0.91, 0.89, 0.8], "examples", 41208, 150000));
    const tm = await import("./tagmatch");
    await tm.find(made.id);
    expect(tm.found.value?.files.map((f) => f.id)).toEqual(rows.map((r) => r.id));
    expect(tm.partly(tm.found.value ?? matchesOf([], []))).toBe(true);
    tm.toggle(rows[2]?.id ?? 0);
    tm.toggle(rows[0]?.id ?? 0);
    expect(tm.pickedFiles()).toEqual([rows[0]?.id, rows[2]?.id]);
    await tm.answerTicked("confirm", "rim light");
    expect(api.confirmTag).toHaveBeenCalledWith([rows[0]?.id, rows[2]?.id], made.id);
    expect(tm.found.value?.files.map((f) => f.id)).toEqual([rows[1]?.id]);
    expect(tm.found.value?.similarity).toEqual([0.89]);
    expect(tm.picked.value.size).toBe(0);
    tm.pickAll(true);
    expect(tm.pickedFiles()).toEqual([rows[1]?.id]);
  });

  it("rejects the tag on those ticked, else the file under the cursor, so they are not offered again (board 134)", async () => {
    const { api, fake } = await freshApi();
    const rows = [211, 212, 213].map(fileRow);
    const made = await api.addNewTag([], "fog");
    fake.models.matches.set(made.id, matchesOf(rows, [0.9, 0.8, 0.7], "description", 3, 3));
    const tm = await import("./tagmatch");
    await tm.find(made.id);
    tm.moveTo(1);
    expect(tm.answerable()).toEqual([212]);
    await tm.answerTicked("reject", "fog");
    expect(api.rejectTag).toHaveBeenCalledWith([212], made.id);
    expect(tm.found.value?.files.map((f) => f.id)).toEqual([211, 213]);
    tm.toggle(213);
    expect(tm.answerable()).toEqual([213]);
  });

  it("gives every image from the one clicked last the state it has with Shift, the rest kept (board 109, D7)", async () => {
    const { api, fake } = await freshApi();
    const rows = [301, 302, 303, 304, 305, 306].map(fileRow);
    const made = await api.addNewTag([], "rim light");
    fake.models.matches.set(made.id, matchesOf(rows, [0.9, 0.8, 0.7, 0.6, 0.5, 0.4], "examples", 6, 6));
    const tm = await import("./tagmatch");
    await tm.find(made.id);
    tm.click(4, { shiftKey: false });
    tm.click(1, { shiftKey: false });
    tm.click(3, { shiftKey: true });
    expect(tm.pickedFiles()).toEqual([302, 303, 304, 305]);
    await tm.find(made.id); // a new list: Shift has nothing to stretch from
    tm.click(2, { shiftKey: true });
    expect(tm.pickedFiles()).toEqual([303]);
    tm.click(5, { shiftKey: false }); // picked: 303, 306
    tm.click(2, { shiftKey: false }); // 303 unpicked: the anchor
    tm.click(5, { shiftKey: true }); // the run unpicks 303 to 306
    expect(tm.pickedFiles()).toEqual([]);
    tm.click(0, { shiftKey: true }); // the anchor stays at 303: 301 to 303 unpicked too
    expect(tm.pickedFiles()).toEqual([]);
  });

  it("says why it cannot: no description, no image similarity model", async () => {
    const { fake } = await freshApi();
    const tm = await import("./tagmatch");
    await tm.find(12);
    expect(tm.problem.value).toBe("not_described");
    fake.models.refuseFind = "no_embedder";
    await tm.again();
    expect(tm.problem.value).toBe("no_embedder");
  });
});

describe("how a tag is scored", () => {
  it("is hidden without an image similarity model", async () => {
    await freshApi();
    const scoring = await import("./tagscoring");
    await scoring.load();
    expect(scoring.shown()).toBe(false);
  });

  it("says not scored, from its description, or from its examples, and sorts the tags that need examples first", async () => {
    const { fake } = await freshApi();
    fake.models.scoring = {
      embedder: "siglip2-so400m",
      minExamples: 5,
      tags: [
        { tag: 1, rule: "linear", positives: 412, negatives: 19, fittedMs: 1, suggestsAt: 0.67, due: false },
        { tag: 2, rule: "phrase", positives: 3, negatives: 0, fittedMs: 1, suggestsAt: 0, due: false },
      ],
      faces: noFaceScoring(),
    };
    const scoring = await import("./tagscoring");
    await scoring.load();
    expect(scoring.shown()).toBe(true);
    const examples = scoring.scoredOf(tag(1, 412));
    const described = scoring.scoredOf(tag(2, 3, "light from behind"));
    const none = scoring.scoredOf(tag(3, 2));
    expect([examples.how, examples.examples]).toEqual(["examples", 412]);
    expect(described.how).toBe("description");
    expect(scoring.scoredOf(tag(4, 0, "a description")).how).toBe("description");
    expect(none).toEqual({ how: "none", rule: undefined, examples: 2, needed: 5 });
    const order = [examples, described, none].sort((a, b) => scoring.sortKey(a) - scoring.sortKey(b));
    expect(order.map((s) => s.how)).toEqual(["none", "description", "examples"]);
  });
});
