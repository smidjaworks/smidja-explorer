// The one in-place name field of the sidebar's rows: pins, collections and
// saved views. Enter or leaving the field keeps the name, Escape goes back.
// The field answers once: closing it after Enter or Escape takes the focus
// out of it, and that focusout must not keep the name (again).

import type { JSX } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { Field } from "../ui";
import { takeFocusSelected } from "../ui/focus";
import { keepComposing } from "../ui/keys";

export interface SidebarNameFieldProps {
  /** The name as it is now. */
  name: string;
  label: string;
  /** What renaming it does, under the field. */
  hint?: string;
  onKeep: (name: string) => void;
  onCancel: () => void;
}

/** Runs only the first of keep and cancel; whichever comes later is ignored. */
export function once(keep: () => void, cancel: () => void): { keep: () => void; cancel: () => void } {
  let done = false;
  const first =
    (run: () => void): (() => void) =>
    () => {
      if (done) return;
      done = true;
      run();
    };
  return { keep: first(keep), cancel: first(cancel) };
}

/** Enter keeps the name, Escape goes back; every key stays in the field. */
function onNameKey(event: KeyboardEvent, keep: () => void, cancel: () => void): void {
  event.stopPropagation();
  if (keepComposing(event)) return;
  if (event.key === "Escape") {
    event.preventDefault();
    cancel();
  } else if (event.key === "Enter") {
    event.preventDefault();
    keep();
  }
}

/** A sidebar row's name as a field: Enter or leaving it keeps the name once, Escape goes back. */
export function SidebarNameField({ name, label, hint, onKeep, onCancel }: SidebarNameFieldProps): JSX.Element {
  const [draft, setDraft] = useState<string>(name);
  const box = useRef<HTMLDivElement>(null);
  const draftNow = useRef<string>(name);
  draftNow.current = draft;
  const [answer] = useState(() => once(() => onKeep(draftNow.current), onCancel));
  useLayoutEffect(() => {
    const input = box.current?.querySelector("input");
    takeFocusSelected(input);
  }, []);
  const { keep, cancel } = answer;
  return (
    <div class="pins__rename" ref={box} onKeyDown={(e) => onNameKey(e, keep, cancel)} onFocusOut={keep}>
      <Field aria-label={label} value={draft} spellcheck={false} hint={hint ?? ""} onChange={setDraft} />
    </div>
  );
}
