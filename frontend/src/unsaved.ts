// A text the owner typed and has not saved, and the one question before it
// is left: Save, Don't save, or stay. A module with such a text registers it
// here; whatever would leave it asks through `leave`: an arrow or Escape, a
// tab that closes, and the app's end, which Go asks about (closing.ts,
// ADR 0040).

import { signal } from "@preact/signals";

/** A text that may not be saved yet. */
export interface Text {
  /** The text typed; null while none is. */
  typed: () => string | null;
  /** It is not the one stored. */
  unsaved: () => boolean;
  /** Stores it and leaves its field; false when it could not be stored. */
  save: () => Promise<boolean>;
  /** Leaves its field, the stored text as it was. */
  drop: () => void;
  /** Brings it on screen. */
  show?: () => void;
}

// A signal, so that what follows anyUnsaved follows a text registered later too.
const texts = signal<ReadonlyMap<string, Text>>(new Map());

/** A module registers its text under its own name. The last to register a name holds it. */
export function unsavedText(name: string, text: Text): void {
  texts.value = new Map(texts.peek()).set(name, text);
}

/** The question that is open: the text, and what comes after the answer; null while none is. */
export const leaving = signal<{ text: Text; then: () => void } | null>(null);

const firstUnsaved = (): Text | undefined => [...texts.value.values()].find((text) => text.unsaved());

/** Whether any text is not saved. */
export const anyUnsaved = (): boolean => firstUnsaved() !== undefined;

/** Leaves a text's field and goes on with `then`; with the text not saved it asks first. */
export function leave(text: Text, then: () => void): void {
  if (text.unsaved()) {
    leaving.value = { text, then };
    return;
  }
  text.drop();
  then();
}

/** Asks for each text not saved, on screen, then goes on with `then`. */
export function leaveAll(then: () => void): void {
  const text = firstUnsaved();
  if (!text) {
    then();
    return;
  }
  text.show?.();
  leave(text, () => leaveAll(then));
}

/** Save: the text is stored, then on; one that could not be stored stays in its field. */
export async function saveAndLeave(): Promise<void> {
  const now = leaving.value;
  leaving.value = null;
  if (now && (await now.text.save())) now.then();
}

/** Don't save: the text as it was, then on. */
export function dropAndLeave(): void {
  const now = leaving.value;
  leaving.value = null;
  now?.text.drop();
  now?.then();
}

/** Escape in the question: back in the field. */
export const stay = (): void => void (leaving.value = null);
