// The kinds of tags in words (ADR 0049 §1): the name of a kind ("Artist"),
// the word in a sentence or on a chip ("artist"), and the label over a
// group of tags of one kind ("Artists").

import type { TagKind } from "../api";
import { t, type MessageKey } from "../i18n";
import { kindOf } from "../kinds";

const NAMES = {
  character: "tags.kind.character",
  series: "tags.kind.series",
  person: "tags.kind.person",
  artist: "tags.kind.artist",
  medium: "tags.kind.medium",
  subject: "tags.kind.subject",
  general: "tags.kind.general",
  meta: "tags.kind.meta",
} as const satisfies Record<TagKind, MessageKey>;

const WORDS = {
  character: "tags.kindWord.character",
  series: "tags.kindWord.series",
  person: "tags.kindWord.person",
  artist: "tags.kindWord.artist",
  medium: "tags.kindWord.medium",
  subject: "tags.kindWord.subject",
  general: "tags.kindWord.general",
  meta: "tags.kindWord.meta",
} as const satisfies Record<TagKind, MessageKey>;

const GROUPS = {
  character: "tags.kindGroup.character",
  series: "tags.kindGroup.series",
  person: "tags.kindGroup.person",
  artist: "tags.kindGroup.artist",
  medium: "tags.kindGroup.medium",
  subject: "tags.kindGroup.subject",
  general: "tags.kindGroup.general",
  meta: "tags.kindGroup.meta",
} as const satisfies Record<TagKind, MessageKey>;

const ARTICLED = {
  character: "tags.kindA.character",
  series: "tags.kindA.series",
  person: "tags.kindA.person",
  artist: "tags.kindA.artist",
  medium: "tags.kindA.medium",
  subject: "tags.kindA.subject",
  general: "tags.kindA.general",
  meta: "tags.kindA.meta",
} as const satisfies Record<TagKind, MessageKey>;

/** The kind of a tag, in words: Character, Artist; an unknown type is General. */
export const kindName = (type: string): string => t(NAMES[kindOf(type)]);

/** The kind as a word inside a sentence or before a name on a chip: character, artist. */
export const kindWord = (type: string): string => t(WORDS[kindOf(type)]);

/** The label over the tags of one kind: Characters, Series, People, Artists. */
export const kindGroup = (kind: TagKind): string => t(GROUPS[kind]);

/** The kind with its article, inside a sentence: a character, an artist. */
export const kindA = (type: string): string => t(ARTICLED[kindOf(type)]);
