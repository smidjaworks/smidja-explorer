// The names the app shipped (ADR 0058, board 119 D5): the medium tags the
// library was seeded with are shown in the app's language while each keeps
// its seeded name. The stored name and the classifier's phrase stay
// English; a tag the owner renamed is theirs and shown as they wrote it.
// Search finds either name (internal/search/shipped.go).

import { textFor } from "./i18n";

/** The seeded names (migrations 20261201000040 and 20261204000010) and the keys of their translations. */
const SHIPPED_MEDIA: Readonly<Partial<Record<string, string>>> = {
  photo: "medium.shipped.photo",
  illustration: "medium.shipped.illustration",
  sketch: "medium.shipped.sketch",
  "3D render": "medium.shipped.render3d",
  screenshot: "medium.shipped.screenshot",
  "pixel art": "medium.shipped.pixelArt",
  "AI-generated": "medium.shipped.aiGenerated",
};

/** A tag's name as the app shows it: a shipped medium's in the app's language, any other as stored. */
export function shownTagName(tag: { readonly name: string; readonly type: string }): string {
  const key = tag.type === "medium" ? SHIPPED_MEDIA[tag.name] : undefined;
  return (key && textFor(key)) || tag.name;
}
