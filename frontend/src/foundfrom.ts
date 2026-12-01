// The codes of review's "Found from" (boards 50 and 60): a source without
// a model, one tagger by its model's ID, the image model's description or
// your examples.

import type { FoundFrom } from "./api";

/** What starts the code of one tagger. */
const TAGGER = "tagger:";

/** The codes that name no model. */
const PLAIN: readonly string[] = ["sidecar", "keyword", "filename", "download", "tagger", "description", "examples"];

/** The "found from" of one tagger. */
export const fromTagger = (model: string): FoundFrom => `${TAGGER}${model}`;

/** The model of a tagger's "found from"; "" for any other. */
export const taggerOf = (from: string): string => (from.startsWith(TAGGER) ? from.slice(TAGGER.length) : "");

/** Whether a text is a "found from" code. */
export const isFoundFrom = (x: string): x is FoundFrom => taggerOf(x) !== "" || PLAIN.includes(x);
