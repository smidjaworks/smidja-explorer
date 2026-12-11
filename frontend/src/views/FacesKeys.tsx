// The keys of the Faces tab (board 163, section 5), as Review's strip: only
// the keys the part under the cursor has. A is always its yes and R its no;
// T names the faces ticked; X marks them, or the face under the cursor,
// not a face (board 212); J and K step the list; the arrows move among the
// faces; Enter opens the photo. Only layout is written here.

import type { JSX } from "preact";
import type { CommandId } from "../commands";
import { hintPartsOf } from "../commandtext";
import * as answers from "../faceanswers";
import * as fp from "../faceparts";
import * as fv from "../faceview";
import { t } from "../i18n";
import { KeyHints, type KeyHint } from "../ui";

/** The key of a command of the tab, as the strip draws it. */
const key = (id: CommandId<"faces">): string[] => hintPartsOf("faces", id);

/** The keys that tick, as Review's (board 109): Space, a run with Shift and a click or the arrows, all with Ctrl+A. */
const tickHints = (): KeyHint[] => [
  { keys: key("tick"), text: t("review.keys.tick") },
  { keys: [t("key.name.shift"), t("key.name.click")], text: t("review.keys.run") },
  { keys: [t("key.name.shift"), t("key.name.arrows")], text: t("review.keys.runKeys") },
  { keys: key("tickAll"), text: t("review.keys.all") },
];

/** The answers of the part under the cursor, by their keys. */
function answerHints(part: fp.Part | undefined): KeyHint[] {
  if (!part) return [];
  if (part.key === "suggested")
    return [
      { keys: key("yes"), text: t("review.keys.confirm") },
      { keys: key("no"), text: t("review.keys.reject") },
    ];
  if (part.key === "confirmed")
    return [
      { keys: key("no"), text: t("faceview.keys.not", { name: fv.nameOf(part.set.tag) }) },
      { keys: key("name"), text: t("faceview.someoneElse") },
    ];
  const name = answers.nameable(part) ? [{ keys: key("name"), text: t("faceview.keys.name") }] : [];
  return part.set.kind === "group" ? [...name, { keys: key("no"), text: t("faceview.apart") }] : name;
}

/** The strip of the keys at the foot of the set. */
export function FacesKeys(): JSX.Element {
  const part = fp.cursorPart();
  const items: KeyHint[] = [
    ...(part && fp.tickable(part) ? tickHints() : []),
    ...answerHints(part),
    ...(part && part.set.kind !== "notface" ? [{ keys: key("notFace"), text: t("faceview.keys.notFace") }] : []),
    { keys: [...key("next"), ...key("previous")], text: t("faceview.keys.choose") },
    { keys: [t("key.name.arrows")], text: t("faceview.keys.move") },
    { keys: key("open"), text: t("faceview.keys.open") },
  ];
  return <KeyHints items={items} aria-label={t("faceview.keys")} />;
}
