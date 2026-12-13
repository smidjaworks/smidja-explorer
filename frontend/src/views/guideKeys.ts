// The keys under the Guide tab (board 139): F1, Ctrl+F, back and forward, Up
// and Down, and F3 through the matches while a search is open (board 141),
// each the binding of its command, written by the one formatter.

import { hintPartsOf, labelOf } from "../commandtext";
import type { CommandId } from "../commands";
import { hits } from "../guide";
import type { KeyHint } from "../ui";

/** The commands the strip shows, Up and Down after them; with a search, Enter and the matches too. */
const SHOWN: readonly CommandId<"guide">[] = ["find", "back", "forward"];
const SEARCHING: readonly CommandId<"guide">[] = ["open", "nextMatch", "previousMatch"];

/** One command as a key hint: its keys, and what it does. */
const hint = (id: CommandId<"guide">): KeyHint => ({ keys: hintPartsOf("guide", id), text: labelOf("guide", id) });

/** Up and Down on one hint: another article, or another result. */
const upDown = (): KeyHint => ({
  keys: [...hintPartsOf("guide", "previous"), ...hintPartsOf("guide", "next")],
  text: labelOf("guide", "previous"),
});

/** The strip of keys under the tab. */
export function keyHintsOf(): KeyHint[] {
  const searching = hits.value === null ? [] : SEARCHING.map(hint);
  return [
    { keys: hintPartsOf("guideKey", "open"), text: labelOf("guideKey", "open") },
    ...SHOWN.map(hint),
    upDown(),
    ...searching,
  ];
}
