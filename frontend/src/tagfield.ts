// What the tag field offers for the text typed (boards 24, 26, ADR 0049 §6).
// The field that adds tags asks Go (TagAPI.Complete), which reads the kind
// prefix from its one table of keys: the UI keeps no copy. The answer gives
// the tags found, the tag Enter puts on (by name, else by an other name),
// and whether Enter makes a new tag, of the kind the prefix names. The
// fields that only choose an existing tag (another name for…, merge into,
// a series) match the vocabulary here, of one kind or with one kind first.

import type * as api from "./api";
import { isKind } from "./kinds";
import { offered, OFFERED } from "./tagging";

/** What a line of the list stands for: a tag by its ID, or the new tag. */
export type Choice = number | "new";

/** The new tag Enter would make: of the kind the prefix names, or General (""). */
export interface NewTag {
  kind: api.TagKind | "";
  name: string;
}

/** The list under the field, and what Enter adds. */
export interface Offer {
  tags: readonly api.Tag[];
  /** Where the tags of other kinds start, under a divider; the length when none do. */
  others: number;
  newTag: NewTag | null;
  first: Choice | undefined;
}

const none: Offer = { tags: [], others: 0, newTag: null, first: undefined };

/** The offer of Go's answer: the tags found, without those on; a new tag only when nothing is matched and nothing is to choose. */
export function fromCompletion(
  c: api.TagCompletion,
  vocabulary: readonly api.Tag[],
  on: ReadonlySet<number>,
  limit: number = OFFERED,
): Offer {
  const byId = new Map(vocabulary.map((t) => [t.id, t]));
  const ids = c.choose.length > 0 ? c.choose : c.tags;
  const tags = ids
    .filter((id) => !on.has(id))
    .map((id) => byId.get(id))
    .filter((t): t is api.Tag => t !== undefined)
    .slice(0, limit);
  const named = c.kind;
  const kind: api.TagKind | "" = isKind(named) ? named : "";
  const newTag = c.name === "" || c.match !== 0 || c.choose.length > 0 ? null : { kind, name: c.name };
  if (c.choose.length > 1) return { tags, others: tags.length, newTag: null, first: undefined };
  const match = c.match !== 0 && !on.has(c.match) && byId.has(c.match) ? c.match : undefined;
  const first: Choice | undefined = match ?? tags[0]?.id ?? (newTag ? "new" : undefined);
  return { tags, others: tags.length, newTag, first };
}

/** The offer of the vocabulary for a field that only chooses a tag: of one kind, or one kind first and the others under a divider. */
export function chooseOffer(
  text: string,
  vocabulary: readonly api.Tag[],
  on: ReadonlySet<number>,
  scope: { only?: api.TagKind; first?: api.TagKind } = {},
): Offer {
  const list = scope.only ? vocabulary.filter((t) => t.type === scope.only) : vocabulary;
  const found = offered(text, list, on, scope.first ? OFFERED * 2 : OFFERED);
  if (found.length === 0) return none;
  if (!scope.first) return { tags: found, others: found.length, newTag: null, first: found[0]?.id };
  const mine = found.filter((t) => t.type === scope.first);
  const rest = found.filter((t) => t.type !== scope.first);
  const tags = [...mine, ...rest].slice(0, OFFERED);
  return { tags, others: Math.min(mine.length, tags.length), newTag: null, first: tags[0]?.id };
}
