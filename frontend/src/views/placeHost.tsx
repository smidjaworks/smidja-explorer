// What a place hands the blocks of an extension's view (ui/blocks/host.ts),
// the same for the dialog (board 198), a part of the viewer (196), a tool
// tab (197) and the settings: the place's presses and the files its view
// names, the app's own copy, links, viewer, tags and colour search, and
// its tag field, the app's chooser for its folder and file fields (board
// 205), and the bridge of its canvases (extensioncanvas.ts). A press that
// leads elsewhere in the window goes through `leave` first (the dialog
// closes).

import { computed } from "@preact/signals";
import type { JSX } from "preact";
import * as colours from "../colours";
import * as chooser from "../extensionchooser";
import { copyText, openURL, type Place } from "../extensionplace";
import * as problem from "../problem";
import * as tabs from "../tabs";
import * as tagging from "../tagging";
import type { BlockHost, CanvasHost, ChooserAt, Place as PlaceKind } from "../ui/blocks/host";
import * as viewer from "../viewer";
import { ExtensionTagInput } from "./ExtensionTagInput";

/** The names of the library's tags, made once per vocabulary rather than per place and draw. */
const libraryNames = computed<ReadonlySet<string>>(() => new Set(tagging.vocabulary.value.map((tag) => tag.name)));

/** Does `go` after `leave`. */
const after =
  (leave: () => void) =>
  <A extends unknown[]>(go: (...args: A) => void) =>
  (...args: A): void => {
    leave();
    go(...args);
  };

/** What a place of the kind hands its blocks: `name` is its extension's, as the chooser says whom it chooses for; `leave` runs before a press that leads elsewhere in the window; `canvas` is the bridge of its canvases, without which none is drawn. */
export function placeHost(
  place: Place,
  kind: PlaceKind,
  name: string,
  leave: () => void = () => undefined,
  canvas?: CanvasHost,
): BlockHost {
  const files = place.files.value;
  const chosen = chooser.chosen.value;
  const away = after(leave);
  const at = (f: ChooserAt): chooser.ChooserFor => ({ kept: place.kept, name, ...f });
  return {
    place: kind,
    press: place.press,
    busy: place.busy.value,
    copy: (text) => void problem.attempt(() => copyText(text)),
    openLink: (url) => void problem.attempt(() => openURL(url)),
    file: (ref) => files.get(ref) ?? chosen.get(ref),
    openFile: away((ref: number) => viewer.openInItsFolder(ref)),
    knownTags: libraryNames.value,
    openTag: away((name: string) => {
      const tag = tagging.vocabulary.value.find((x) => x.name === name);
      if (tag) void tabs.showTagged(tag.id);
    }),
    searchColour: away((hex: string) => colours.add(hex)),
    chooseFolder: (f, current) => chooser.chooseFolder(at(f), current),
    chooseFile: (f, current) => chooser.chooseFile(at(f), current),
    tagInput: (props): JSX.Element => <ExtensionTagInput {...props} />,
    canvas,
  };
}
