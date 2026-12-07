// A person searched by name (board 159, ADR 0065 §7): person: finds the
// pictures tagged and those where the face was recognised. Go says in the
// search state how each person is found and counts them; this module asks
// Go how each row on screen was found, for the rows drawn only, and says it
// in words: the tile's caption, the details' Found by, the strip's line and
// buttons, the banners, the list's line. Go sends codes and numbers; the
// words are the catalogue's (ADR 0030).

import { signal } from "@preact/signals";
import * as api from "./api";
import { formatPercent, t } from "./i18n";
import * as filtering from "./filtering";
import { drawnBox } from "./faceplace";
import * as problem from "./problem";
import * as review from "./review";
import * as s from "./state";
import * as terms from "./searchterms";
import { openModels, openTags, reviewGroup } from "./tabs";
import { asTurn } from "./transform";

/** The person whose rows say how they were found: the first searched by face. */
export const facePerson = (search: api.SearchState): api.PersonSearch | undefined =>
  search.people.find((p) => p.faces === "on");

/** The person the strip counts: the only one searched by face, while no sentence orders the files. */
export function stripPerson(search: api.SearchState): api.PersonSearch | undefined {
  const found = search.people.filter((p) => p.faces === "on");
  return found.length === 1 && !search.sentence.asked ? found[0] : undefined;
}

// ---- how each row on screen was found ----

/** The matches held, for the text in `heldFor`; rows found neither way are held as null. */
const held = new Map<number, api.PersonMatch | null>();
const asked = new Set<number>();
let heldFor = "";
/** Goes up when matches arrive, so the rows draw again. */
export const personVersion = signal(0);

/** The matches held are for another text than the list on screen: they go. */
function followText(text: string): void {
  if (text === heldFor) return;
  heldFor = text;
  held.clear();
  asked.clear();
  personVersion.value++;
}

/** Asks how these rows were found, for the rows on screen only and only while a person is searched by face; each row once for the text listed. */
export function needPersonMatches(ids: readonly number[]): void {
  const { search, text } = s.searched.value;
  const on = facePerson(search) !== undefined;
  followText(on ? text : "");
  if (!on) return;
  const missing = ids.filter((id) => !held.has(id) && !asked.has(id));
  if (missing.length === 0) return;
  for (const id of missing) asked.add(id);
  api
    .personMatches(missing, text)
    .then((got) => {
      if (text !== heldFor) return;
      const byId = new Map(got.map((m) => [m.id, m]));
      for (const id of missing) held.set(id, byId.get(id) ?? null);
      personVersion.value++;
    })
    .catch((err: unknown) => {
      for (const id of missing) asked.delete(id);
      problem.complain(err);
    });
}

/** How a row was found by the person searched; undefined while not known, not found that way, or no person is searched by face. */
export function personMatchOf(id: number): api.PersonMatch | undefined {
  void personVersion.value;
  const { search, text } = s.searched.value;
  if (facePerson(search) === undefined || text !== heldFor) return undefined;
  return held.get(id) ?? undefined;
}

/** A tile's caption: Tagged, By face with the score, or Tagged and by face. */
export function captionText(m: api.PersonMatch): string {
  if (m.tagged && m.face) return t("person.caption.both");
  return m.face ? t("person.caption.face", { score: formatPercent(m.score) }) : t("person.caption.tagged");
}

/** The details' Found by: Tag, Face, or Tag and face. */
export function foundByText(m: api.PersonMatch): string {
  if (m.tagged && m.face) return t("person.foundBy.both");
  return m.face ? t("person.foundBy.face") : t("person.foundBy.tag");
}

/** The details' score: the face's, empty for a picture found by the tag alone. */
export const scoreText = (m: api.PersonMatch): string => (m.face ? formatPercent(m.score) : "");

/** A face's box as fractions of a tile: the picture turned as the owner turned it, then cut to the tile's shape as the picture is (it covers the tile). `ratio` is the picture's width over its height as shown, `tile` the tile's. */
export function boxOnTile(box: api.FaceBox, turn: number, ratio: number, tile: number): api.FaceBox {
  const b = drawnBox(box, { turn: asTurn(turn), flipX: false, flipY: false });
  if (!(ratio > 0) || !(tile > 0)) return b;
  if (ratio > tile) {
    const shown = tile / ratio; // the part of the width the tile shows
    return { x: (b.x - (1 - shown) / 2) / shown, y: b.y, w: b.w / shown, h: b.h };
  }
  const shown = ratio / tile;
  return { x: b.x, y: (b.y - (1 - shown) / 2) / shown, w: b.w, h: b.h / shown };
}

// ---- the strip, the banners and the list ----

/** The strip's "N more are not sure" after its line; undefined for none. */
export function unsureText(search: api.SearchState): string | undefined {
  const p = stripPerson(search);
  return p && p.unsure > 0 ? t("person.unsure", { count: p.unsure }) : undefined;
}

/** "Only by face": the pictures recognised and not tagged yet, person:X -tag:X (board 159, Q7). */
export function onlyByFace(p: api.PersonSearch): void {
  const f = filtering.filter.value;
  const term: terms.SearchTerm = { key: "tag", value: p.name, negated: true };
  filtering.changeFilter({ ...f, terms: terms.addTerm(f.terms, term) });
}

/** "Review N": Review on the person's Not sure items, found by face. */
export function reviewUnsure(p: api.PersonSearch): void {
  review.tagList.filter("from", "face");
  reviewGroup("unsure", review.tagKey(p.tag));
}

/** A banner above the results: what it says, and its one way on. */
export interface PersonBanner {
  text: string;
  action?: { label: string; run: () => void };
}

/** Why a person is found by the tag alone, or that faces are still looked for (board 159, Q6); none outside the library, where faces are never read. */
export function bannerOf(search: api.SearchState, inLibrary: boolean): PersonBanner | undefined {
  if (!inLibrary) return undefined;
  const off = search.people.find((p) => p.faces !== "on");
  if (off?.faces === "off") {
    return {
      text: t("person.banner.off", { name: off.name }),
      action: { label: t("person.banner.openTag"), run: () => openTags(off.tag) },
    };
  }
  if (off?.faces === "models") {
    return {
      text: t("person.banner.models", { name: off.name }),
      action: { label: t("person.banner.openModels"), run: openModels },
    };
  }
  const looking = search.people.find((p) => p.faces === "on" && p.looking > 0);
  return looking ? { text: t("person.banner.looking", { count: looking.looking, name: looking.name }) } : undefined;
}

/** The list's line for a tag (board 159), its kind named `kind`: a person recognised by face says how many are tagged and how many more by face; another person how many are tagged. */
export function personHint(tag: api.Tag, kind: string): string | undefined {
  if (tag.type !== "person") return undefined;
  if (tag.byFace && tag.foundByFace > 0)
    return t("person.hint.faces", { kind, tagged: tag.count, faces: tag.foundByFace });
  return t("person.hint.tagged", { kind, tagged: tag.count });
}
