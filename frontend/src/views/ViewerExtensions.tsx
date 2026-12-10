// The extensions' parts of the viewer's panel (board 196): one part a
// viewer place of an extension granted ui.viewer, for the kinds of file it
// names, after the app's own parts and before Sent; none while every
// extension is off. Folded at first, as the board's D3 says: nothing is
// asked of the tool, and nothing given, until the owner opens it; open, it
// is asked again when the file changes, once the new file's kind is known
// (the part keeps the last file's view meanwhile, so a place for other
// kinds is never asked about it). Folded while it shows the view of
// this file, the view's title is its summary. The only markup written here
// is layout.

import { useEffect, useRef } from "preact/hooks";
import type { JSX } from "preact";
import type { Extension, ExtensionPlace } from "../api";
import * as x from "../extensions";
import { partsOpen, placesIn, placeTitle, setPartOpen, shownFor, shownKey } from "../extensionshown";
import { ExtensionShownFrame } from "./ExtensionShownFrame";

export interface ViewerExtensionsProps {
  /** The file shown. */
  id: number;
  /** Its kind, once its row has come; "" until then, while the parts of the file before stay. */
  kind: string;
}

/** A file whose kind is known. */
export interface KnownFile {
  id: number;
  kind: string;
}

/** The last file whose kind is known: this one once its row has come, else the one before ({0, ""} at first). A part is drawn for that kind and asked about that file, so it stays, with its view, while the new file's row is on its way. */
export function knownFile(last: KnownFile, id: number, kind: string): KnownFile {
  if (kind === "") return last;
  return last.id === id && last.kind === kind ? last : { id, kind };
}

/** knownFile, kept across draws. */
function useKnownFile(id: number, kind: string): KnownFile {
  const last = useRef<KnownFile>({ id: 0, kind: "" });
  last.current = knownFile(last.current, id, kind);
  return last.current;
}

/** The parts of the extensions with a viewer place for the file's kind. */
export function ViewerExtensions({ id, kind }: ViewerExtensionsProps): JSX.Element | null {
  const list = x.list.value?.extensions ?? [];
  const known = useKnownFile(id, kind);
  const places = known.kind === "" ? [] : placesIn(list, x.allOn.value, "viewer", known.kind);
  if (places.length === 0) return null;
  return (
    <>
      {places.map(({ e, place }) => (
        <ViewerPart key={`${e.id}/${place.id}`} e={e} place={place} file={known.id} />
      ))}
    </>
  );
}

export interface ViewerPartProps {
  e: Extension;
  place: ExtensionPlace;
  file: number;
}

/** One extension's part: asked when opened and when the file changes while it is open; forgotten when folded or gone. */
function ViewerPart({ e, place, file }: ViewerPartProps): JSX.Element {
  const key = shownKey("viewer", e.id, place.id);
  const shown = shownFor("viewer", e, place);
  const open = partsOpen.value.has(key);
  useEffect(() => {
    if (open) shown.show(shown.state.peek().kind === "idle" ? "shown" : "file", file);
  }, [open, file, shown]);
  useEffect(() => () => shown.hide(), [shown]);
  const title = shown.file.value === file ? shown.place.shown.value?.view.title : undefined;
  return (
    <ExtensionShownFrame
      shown={shown}
      e={e}
      title={placeTitle(place)}
      open={open}
      onToggle={(next) => setPartOpen(key, next)}
      {...(title ? { summary: title } : {})}
    />
  );
}
