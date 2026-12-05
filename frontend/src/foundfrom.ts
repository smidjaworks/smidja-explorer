// The codes of review's "Found from" (boards 50, 60 and 92): a source
// without a model, one tagger by its model's ID, the image model's
// description or your examples, the description model's checks or the new
// names it read, by its model's ID.

import type { FoundFrom } from "./api";

/** What starts the code of one tagger. */
const TAGGER = "tagger:";

/** The codes that name no model. */
const PLAIN: readonly string[] = [
  "sidecar",
  "keyword",
  "filename",
  "download",
  "tagger",
  "description",
  "examples",
  "caption_match",
  "face",
];

/** The "found from" of one tagger. */
export const fromTagger = (model: string): FoundFrom => `${TAGGER}${model}`;

/** The model of a tagger's "found from"; "" for any other. */
export const taggerOf = (from: string): string => (from.startsWith(TAGGER) ? from.slice(TAGGER.length) : "");

/** What starts the codes of the description model's two ways of finding. */
const CHECKED = "matcher:";
const READ = "resolver:";

/** The "found from" of the description model's checks, and of the new names it read. */
export const fromChecked = (model: string): FoundFrom => `${CHECKED}${model}`;
export const fromNamesRead = (model: string): FoundFrom => `${READ}${model}`;

/** The description model a "found from" names; "" for any other. */
export function describerOf(from: string): string {
  if (from.startsWith(CHECKED)) return from.slice(CHECKED.length);
  return from.startsWith(READ) ? from.slice(READ.length) : "";
}

/** Whether a text is a "found from" code. */
export const isFoundFrom = (x: string): x is FoundFrom =>
  taggerOf(x) !== "" || describerOf(x) !== "" || PLAIN.includes(x);
