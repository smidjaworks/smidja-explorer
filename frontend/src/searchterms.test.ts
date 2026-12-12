import { describe, expect, it } from "vitest";
import type { Tag } from "./api";
import * as st from "./searchterms";

const tag = (id: number, name: string, type: string, count: number, aliases: string[] = []): Tag => ({
  id,
  name,
  type,
  series: [],
  characters: 0,
  otherNames: [],
  count,
  suggested: 0,
  aliases,
  description: "",
  media: "any",
  byFace: false,
  foundByFace: 0,
  builtin: "",
  links: [],
});

// Most used first, as the Go side lists them.
const armor = tag(1, "armor", "general", 1204);
const plate = tag(2, "armour plate", "general", 88, ["armor plate"]);
const armorer = tag(3, "armorer_k", "artist", 12);
const rim = tag(4, "rim light", "general", 214, ["rim_lighting"]);
const vocabulary = [armor, plate, armorer, rim];

describe("terms in the syntax", () => {
  it("writes a term as Go reads it, quoting a value with a space", () => {
    expect(st.termText({ key: "tag", value: "armor", negated: false })).toBe("tag:armor");
    expect(st.termText({ key: "tag", value: "rim light", negated: true })).toBe('-tag:"rim light"');
    expect(st.termText({ key: "batch", value: 'armor "refs"', negated: false })).toBe('batch:"armor refs"');
  });

  it("sends the chips first, then the text as typed", () => {
    const chips: st.SearchTerm[] = [{ key: "site", value: "pixiv", negated: false }];
    expect(st.queryText(chips, "  golden arm* ")).toBe("site:pixiv golden arm*");
    expect(st.queryText([], "  ")).toBe("");
  });

  it("reads a term being typed, a minus only before a tag key", () => {
    expect(st.readTerm("tag:arm")).toEqual({ key: "tag", negated: false, value: "arm", quoted: false, closed: true });
    expect(st.readTerm('-Artist:"armorer')).toEqual({
      key: "artist",
      negated: true,
      value: "armorer",
      quoted: true,
      closed: false,
    });
    expect(st.readTerm("-site:pixiv")).toBeUndefined();
    expect(st.readTerm("kind:video")).toBeUndefined();
    expect(st.readTerm("golden")).toBeUndefined();
  });

  it("finds where the last piece starts, a quoted value with a space being one piece", () => {
    expect(st.lastTokenStart("golden tag:arm")).toBe(7);
    expect(st.lastTokenStart('golden tag:"rim li')).toBe(7);
    expect(st.lastToken("golden ")).toBe("");
  });
});

describe("chips", () => {
  it("makes a chip of a finished tag the vocabulary has, by name or alias, on a space", () => {
    expect(st.complete("golden tag:rim_light ", vocabulary, true)).toEqual({
      term: { key: "tag", value: "rim_light", negated: false },
      text: "golden ",
    });
    expect(st.complete("tag:rim_lighting ", vocabulary, true)?.term.value).toBe("rim_lighting");
    expect(st.complete('-tag:"armor plate" ', vocabulary, true)?.term).toEqual({
      key: "tag",
      value: "armor plate",
      negated: true,
    });
  });

  it("leaves a name no tag has, an open quote and a bare key as text", () => {
    expect(st.complete("tag:rim_lite ", vocabulary, true)).toBeUndefined();
    expect(st.complete('tag:"rim light ', vocabulary, true)).toBeUndefined();
    expect(st.complete("tag: ", vocabulary, true)).toBeUndefined();
    expect(st.complete("artist:armor ", vocabulary, true)).toBeUndefined(); // armor is no artist
    expect(st.complete("tag:armor", vocabulary, true)).toBeUndefined(); // no space typed yet
  });

  it("makes a chip on Enter, and of any site or batch", () => {
    expect(st.complete("tag:armor", vocabulary, false)?.term.key).toBe("tag");
    expect(st.complete("site:pixiv ", vocabulary, true)?.term).toEqual({ key: "site", value: "pixiv", negated: false });
    expect(st.complete('batch:"armor refs" ', vocabulary, true)?.term.value).toBe("armor refs");
  });

  it("keeps one site or batch, the last, and no chip twice", () => {
    const site: st.SearchTerm = { key: "site", value: "pixiv", negated: false };
    const batch: st.SearchTerm = { key: "batch", value: "refs", negated: false };
    const armorChip: st.SearchTerm = { key: "tag", value: "armor", negated: false };
    expect(st.addTerm([armorChip, site], batch)).toEqual([armorChip, batch]);
    expect(st.addTerm([armorChip], { ...armorChip, value: "ARMOR" })).toEqual([{ ...armorChip, value: "ARMOR" }]);
    expect(st.removeTerm([armorChip, site], site)).toEqual([armorChip]);
    expect(st.namesSource([armorChip])).toBe(false);
    expect(st.namesSource([armorChip, batch])).toBe(true);
  });

  it("shows a tag chip by the tag's own name, crossed out when negated", () => {
    expect(st.tagChipName({ key: "tag", value: "rim_lighting", negated: false }, vocabulary)).toBe("rim light");
    expect(st.tagChipName({ key: "tag", value: "gone_tag", negated: false }, vocabulary)).toBe("gone tag");
    expect(st.chipVariant({ key: "tag", value: "wip", negated: true })).toBe("excluded");
    expect(st.chipVariant({ key: "tag", value: "wip", negated: false })).toBe("filter");
  });
});

describe("the list under the field", () => {
  it("offers tags by name or another name, written with their kind's key", () => {
    const found = st.suggest("tag:arm", vocabulary);
    expect(found.map((s) => s.label)).toEqual(["tag:armor", "tag:armour plate", "artist:armorer_k"]);
    expect(found.map((s) => s.alias)).toEqual([undefined, undefined, undefined]);
    const byAlias = st.suggest('tag:"armor pl', vocabulary);
    expect(byAlias.map((s) => [s.label, s.alias])).toEqual([["tag:armour plate", "armor plate"]]);
  });

  it("keeps to the kind of an artist:, character: or series: term, and to the limit", () => {
    expect(st.suggest("artist:arm", vocabulary).map((s) => s.tag.id)).toEqual([3]);
    expect(st.suggest("-tag:arm", vocabulary, 1).map((s) => s.label)).toEqual(["-tag:armor"]);
  });

  it("offers nothing for words, a bare key, a site or a closed quote", () => {
    expect(st.suggest("armor", vocabulary)).toEqual([]);
    expect(st.suggest("tag:", vocabulary)).toEqual([]);
    expect(st.suggest("site:pix", vocabulary)).toEqual([]);
    expect(st.suggest('tag:"armor"', vocabulary)).toEqual([]);
  });

  it("replaces the piece being typed with the tag picked", () => {
    const [, , artist] = st.suggest("golden -tag:arm", vocabulary);
    expect(artist && st.pick("golden -tag:arm", artist)).toEqual({
      term: { key: "artist", value: "armorer_k", negated: true },
      text: "golden ",
    });
  });
});

describe("medium: (board 58)", () => {
  const sketch = tag(7, "sketch", "medium", 30, ["rough sketch"]);
  const media = [...vocabulary, sketch];

  it("names a group by its key, in any case, or a medium tag by name or alias", () => {
    expect(st.mediumGroupOf("Art")).toBe("art");
    expect(st.mediumGroupOf("sketch")).toBeUndefined();
    expect(st.mediumKnown("AI", media)).toBe(true);
    expect(st.mediumKnown("rough_sketch", media)).toBe(true);
    expect(st.mediumKnown("armor", media)).toBe(false);
  });

  it("becomes a chip, with or without a minus, once it names a group or a medium tag", () => {
    expect(st.complete("medium:art ", media, true)).toEqual({
      term: { key: "medium", value: "art", negated: false },
      text: "",
    });
    expect(st.complete("-medium:sketch", media, false)?.term).toEqual({
      key: "medium",
      value: "sketch",
      negated: true,
    });
    expect(st.complete("medium:watercolour ", media, true)).toBeUndefined();
    expect(st.termText({ key: "medium", value: "3D render", negated: false })).toBe('medium:"3D render"');
  });
});

describe("like: (board 73)", () => {
  const like = (value: string): st.SearchTerm => ({ key: "like", value, negated: false });

  it("reads a sentence as a chip once its quote is closed, with no minus", () => {
    expect(st.complete('like:"a knight at dusk" ', vocabulary, true)).toEqual({
      term: like("a knight at dusk"),
      text: "",
    });
    expect(st.complete('golden like:"a knight"', vocabulary, false)).toEqual({
      term: like("a knight"),
      text: "golden ",
    });
    expect(st.complete("like:dusk ", vocabulary, true)).toEqual({ term: like("dusk"), text: "" });
    expect(st.complete('like:"a knight at ', vocabulary, true)).toBeUndefined();
    expect(st.complete('like:"" ', vocabulary, true)).toBeUndefined();
    expect(st.readTerm('-like:"a knight"')).toBeUndefined();
  });

  it("writes a sentence quoted, and one replaces the other", () => {
    expect(st.termText(like("dusk"))).toBe('like:"dusk"');
    expect(st.queryText([like('a "red" knight')], "golden")).toBe('like:"a red knight" golden');
    const tagged: st.SearchTerm = { key: "tag", value: "armor", negated: false };
    expect(st.addTerm([tagged, like("first")], like("second"))).toEqual([tagged, like("second")]);
  });

  it("sends a sentence only once it is a chip, never one being typed", () => {
    expect(st.queryText([], 'golden like:"a knight at')).toBe("golden");
    expect(st.queryText([], 'like:"a knight at dusk" golden')).toBe("golden");
    expect(st.queryText([], "Like:knight")).toBe("");
    expect(st.queryText([like("a knight")], 'tag:"red armour" like:"a hor')).toBe('like:"a knight" tag:"red armour"');
    expect(st.withoutSentence('"a phrase"  arm*')).toBe('"a phrase" arm*');
  });

  it("offers plain text as a sentence, not a key's term", () => {
    expect(st.offersSentence("a knight at dusk")).toBe(true);
    expect(st.offersSentence("knight tag:arm")).toBe(false);
    expect(st.offersSentence('like:"a knight')).toBe(false);
    expect(st.offersSentence("   ")).toBe(false);
    expect(st.sentenceTerm('  a  "knight"  at dusk ')).toEqual(like("a knight at dusk"));
  });
});

describe("colours in the line (board 78)", () => {
  const colour = (value: string, negated = false): st.SearchTerm => ({ key: "color", value, negated });

  it("reads a hex code of 3 or 6 digits, # or not, written lower case with its #", () => {
    expect(st.hexCode("#C03030")).toBe("#c03030");
    expect(st.hexCode("c33")).toBe("#cc3333");
    expect(st.hexCode("teal")).toBeUndefined();
    expect(st.hexCode("#12345")).toBeUndefined();
    expect(st.hexCodes("#c03030,2f6fb5")).toEqual(["#c03030", "#2f6fb5"]);
    expect(st.hexCodes("#c03030,teal")).toBeUndefined();
  });

  it("makes a chip of color: or colour: once finished, one per colour, the minus kept", () => {
    expect(st.complete("harbour colour:2F6FB5 ", [], true)).toEqual({ term: colour("#2f6fb5"), text: "harbour " });
    expect(st.complete("-color:#151515", [], false)).toEqual({ term: colour("#151515", true), text: "" });
    expect(st.complete("color:#c03030,#2f6fb5 ", [], true)).toEqual({
      term: colour("#c03030"),
      text: "",
      more: [colour("#2f6fb5")],
    });
    expect(st.complete("color:teal ", [], true)).toBeUndefined();
    expect(st.termText(colour("#151515", true))).toBe("-color:#151515");
    expect(st.coloursOf([colour("#c03030"), colour("#151515", true)])).toEqual(["#c03030"]);
  });

  it("offers the recent colours that start with what is typed, and only while color: is typed", () => {
    const recent = ["#b3402a", "#b34a3c", "#2f3b4a"];
    expect(st.suggestColours("color:", recent)).toEqual(recent);
    expect(st.suggestColours("sea color:#b3", recent)).toEqual(["#b3402a", "#b34a3c"]);
    expect(st.suggestColours("color:#c03030,2f", recent)).toEqual(["#2f3b4a"]);
    expect(st.suggestColours("tag:b3", recent)).toBeUndefined();
    expect(st.pickColour("sea -color:#b3", "#b3402a")).toEqual({ term: colour("#b3402a", true), text: "sea " });
    expect(st.typesColour("sea colour:")).toBe(true);
    expect(st.typesColour("sea")).toBe(false);
  });
});

describe("person: (board 159)", () => {
  const people = [
    tag(1, "Mira Hoshi", "person", 31),
    tag(2, "Mirage", "general", 12),
    tag(3, "Kei Arima", "person", 22),
  ];

  it("offers only people after person:, and a person picked after tag: is written person:", () => {
    expect(st.suggest("person:k", people).map((s) => s.label)).toEqual(["person:Kei Arima"]);
    expect(st.suggest("tag:mir", people).map((s) => s.label)).toEqual(["person:Mira Hoshi", "tag:Mirage"]);
    const [first] = st.suggest("tag:mir", people);
    if (!first) throw new Error("a line");
    expect(st.pick("tag:mir", first).term).toEqual({ key: "person", value: "Mira Hoshi", negated: false });
  });

  it("makes a chip of person:, and of cosplayer: and model: as person:, a minus kept", () => {
    expect(st.complete('person:"Mira Hoshi" ', people, true)?.term).toEqual({
      key: "person",
      value: "Mira Hoshi",
      negated: false,
    });
    expect(st.complete("-model:kei_arima ", people, true)?.term).toEqual({
      key: "person",
      value: "kei_arima",
      negated: true,
    });
    expect(st.complete("person:mirage ", people, true)).toBeUndefined();
    expect(st.termText({ key: "person", value: "Mira Hoshi", negated: true })).toBe('-person:"Mira Hoshi"');
  });
});
