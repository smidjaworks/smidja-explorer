// The field a file or folder is renamed in, in place of its name (design
// board 15). It opens with the name selected without its ending; Enter
// saves, Escape cancels, Tab saves and goes on to the next entry, and
// leaving the field saves. The keys stay in the field: the grid around it
// does not move its cursor or open the entry.

import type { JSX } from "preact";
import { useLayoutEffect, useRef } from "preact/hooks";
import type { NameCheck, NewName } from "../api";
import { formatChoices, formatList, t } from "../i18n";
import * as rn from "../renaming";
import { Field } from "../ui";
import { takeFocus } from "../ui/focus";
import { keepComposing } from "../ui/keys";

export interface NameFieldProps {
  /** On a raised surface, such as a selected row, so the well stays visible. */
  ground?: "panel";
  /** Tab: after saving, the next entry, given what was just renamed. Without it Tab saves and leaves. */
  onTab?: (from: rn.Target) => void;
}

/** What is wrong with the name, as a sentence. */
export function problemText(found: NameCheck, kind: rn.Target["kind"]): string {
  switch (found.problem) {
    case "name_chars":
      return found.chars
        ? t("rename.problem.name_chars", { chars: formatChoices(Array.from(found.chars)) })
        : t("rename.problem.name_control");
    case "name_taken":
      return t(kind === "file" ? "rename.problem.name_taken.file" : "rename.problem.name_taken.dir");
    case "name_empty":
    case "name_end":
    case "name_reserved":
    case "name_long":
      return t(`rename.problem.${found.problem}`);
  }
  return found.problem;
}

/** The files renamed with the one typed (board 257): each from and to. */
const alsoText = (also: readonly NewName[]): string =>
  t("rename.also", { names: formatList(also.map((n) => t("rename.also.one", { from: n.from, to: n.to }))) });

/** Enter, Escape and Tab do what the field says; every key stays in the field. */
function onKey(event: KeyboardEvent, onTab: ((from: rn.Target) => void) | undefined): void {
  event.stopPropagation();
  if (keepComposing(event)) return;
  if (event.key === "Escape") {
    event.preventDefault();
    rn.cancel();
  } else if (event.key === "Enter") {
    event.preventDefault();
    void rn.commit();
  } else if (event.key === "Tab" && !event.shiftKey && !event.ctrlKey) {
    event.preventDefault();
    const from = rn.target.value;
    void rn.commit().then((done) => {
      if (done && from) onTab?.(from);
    });
  }
}

/**
 * Focuses the input once and selects the name without its ending. When the
 * field goes, the focus goes back to what holds it, such as the grid, so the
 * keys work there again.
 */
function useSelectStem(box: { current: HTMLDivElement | null }, stem: number): void {
  useLayoutEffect(() => {
    const input = box.current?.querySelector("input");
    const holder = box.current?.parentElement?.closest<HTMLElement>("[tabindex]");
    takeFocus(input, { preventScroll: true });
    input?.setSelectionRange(0, stem);
    // The input is still on the page while this runs; whether the focus was
    // lost with it is known only once it is gone.
    return () =>
      setTimeout(() => {
        const lost = document.activeElement === null || document.activeElement === document.body;
        if (lost && holder?.isConnected) takeFocus(holder, { preventScroll: true });
      });
  }, []);
}

/** The name being typed, with what is wrong with it under it. */
export function NameField({ ground, onTab }: NameFieldProps): JSX.Element | null {
  const box = useRef<HTMLDivElement>(null);
  const now = rn.target.value;
  useSelectStem(box, now ? rn.stemLength(now) : 0);
  if (!now) return null;
  const found = rn.problem.value;
  const also = rn.also.value;
  const stop = (event: Event): void => event.stopPropagation();
  return (
    <div
      class="name-field"
      ref={box}
      onKeyDown={(e) => onKey(e, onTab)}
      onMouseDown={stop}
      onClick={stop}
      onDblClick={stop}
      onContextMenu={stop}
      onFocusOut={() => void rn.commit()}
    >
      <Field
        aria-label={t("rename.label")}
        value={rn.draft.value}
        spellcheck={false}
        onChange={rn.type}
        {...(ground ? { ground } : {})}
        {...(found ? { error: problemText(found, now.kind) } : {})}
      />
      {also.length > 0 && !found ? <p class="name-field__also">{alsoText(also)}</p> : null}
    </div>
  );
}
