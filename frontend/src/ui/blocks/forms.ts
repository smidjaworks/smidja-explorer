// What a view keeps of its forms while it is shown (ViewBlocks holds it):
// the values the owner gave, by "<form>.<field>", so a patch keeps them while
// the form's id and the field's name stay; the error lines, the app's own
// checks and the tool's errors reply, each cleared when its field changes;
// and the field that takes the focus after a failed check or an errors reply.
// A new whole view (viewCount) drops the values and the errors.

import { useEffect, useRef, useState } from "preact/hooks";
import type { Values } from "./host";
import { checkForm, shownValue, type FieldError, type FieldValue } from "./formvalues";
import type { Block, FormBlock, FormField } from "./types";

/** The key of a field in a view: its form's id and its name, as values and errors name it. */
export const fieldKey = (form: string, name: string): string => `${form}.${name}`;

/** The field that takes the focus, and a count so the same field takes it again. */
export interface FocusAsk {
  key: string;
  n: number;
}

/** The forms of a view as its blocks reach them. */
export interface FormsAccess {
  /** The value a field shows: the owner's, else its starting one. */
  value: (form: FormBlock, field: FormField) => FieldValue;
  /** The owner gave a field a value: kept, and its error line cleared. */
  change: (form: string, name: string, value: FieldValue) => void;
  error: (form: string, name: string) => FieldError | undefined;
  /** A form's submit: its values by field name, or null when a field fails (its error shown, the focus moved to it); also, a value given in the same press (a switch that sends). */
  submit: (form: FormBlock, also?: { name: string; value: FieldValue }) => Values | null;
  /** A button of actions: every form without a submit, by "<form>.<field>", or null when a field fails. */
  loose: () => Values | null;
  focus: FocusAsk | null;
  /** The focus was taken. */
  focused: () => void;
}

/** Every form of a view, in order, also those in a section or a card. */
export function formsOf(blocks: readonly Block[]): FormBlock[] {
  return blocks.flatMap((b): FormBlock[] => {
    if (b.type === "form") return [b];
    if (b.type === "section" || b.type === "card") return formsOf(b.blocks);
    return [];
  });
}

/** The first of the keys in the forms' order, or undefined. */
function firstKey(forms: readonly FormBlock[], keys: ReadonlySet<string>): string | undefined {
  for (const form of forms) {
    const field = form.fields.find((f) => keys.has(fieldKey(form.id, f.name)));
    if (field) return fieldKey(form.id, field.name);
  }
  return undefined;
}

/** A state that belongs to one key (a whole view, a view's id): read under another key it is `start` again, and a change is made to the key's own. */
export function useHeldFor<K, T>(key: K, start: T): [T, (update: (now: T) => T) => void] {
  const [held, setHeld] = useState<{ key: K; value: T }>({ key, value: start });
  const value = Object.is(held.key, key) ? held.value : start;
  return [value, (update) => setHeld((h) => ({ key, value: update(Object.is(h.key, key) ? h.value : start) }))];
}

const NONE: ReadonlyMap<string, never> = new Map<string, never>();

/** A change of a view's map, from the map as it is then (two changes before a draw both count). */
type MapUpdate<V> = (now: ReadonlyMap<string, V>) => ReadonlyMap<string, V>;

/** A map that belongs to the view drawn now, and its setter, which takes the change: read as empty once another view came. */
function useViewMap<V>(viewCount: number): [ReadonlyMap<string, V>, (update: MapUpdate<V>) => void] {
  return useHeldFor<number, ReadonlyMap<string, V>>(viewCount, NONE);
}

/** The map without one key. */
const without = <V>(map: ReadonlyMap<string, V>, key: string): ReadonlyMap<string, V> =>
  map.has(key) ? new Map([...map].filter(([k]) => k !== key)) : map;

/** The tool's errors reply as error lines, and the focus to the first of them. */
function useReplyErrors(
  replied: Readonly<Record<string, string>> | undefined,
  show: (errors: ReadonlyMap<string, FieldError>) => void,
): void {
  // Only a new reply shows its errors: show is read from the last render.
  const latest = useRef(show);
  latest.current = show;
  useEffect(() => {
    if (!replied) return;
    latest.current(
      new Map(Object.entries(replied).map(([key, text]): [string, FieldError] => [key, { code: "tool", text }])),
    );
  }, [replied]);
}

/** What a view keeps of its forms: their values, errors and focus, for a view with these blocks. */
export function useForms(
  blocks: readonly Block[],
  replied: Readonly<Record<string, string>> | undefined,
  viewCount: number,
): FormsAccess {
  const forms = formsOf(blocks);
  const [given, setGiven] = useViewMap<FieldValue>(viewCount);
  const [errors, setErrors] = useViewMap<FieldError>(viewCount);
  const [focus, setFocus] = useState<FocusAsk | null>(null);
  const show = (next: ReadonlyMap<string, FieldError>): void => {
    setErrors(() => next);
    const key = firstKey(forms, new Set(next.keys()));
    if (key !== undefined) setFocus({ key, n: (focus?.n ?? 0) + 1 });
  };
  useReplyErrors(replied, show);
  const check = (
    list: readonly FormBlock[],
    prefixed: boolean,
    read = (key: string) => given.get(key),
  ): Values | null => {
    const values: Record<string, unknown> = {};
    const failed = new Map<string, FieldError>();
    for (const form of list) {
      const result = checkForm(form, (name) => read(fieldKey(form.id, name)));
      if (!result.ok) result.problems.forEach((p, name) => failed.set(fieldKey(form.id, name), p));
      else for (const [name, v] of Object.entries(result.values)) values[prefixed ? fieldKey(form.id, name) : name] = v;
    }
    if (failed.size === 0) return values;
    show(failed);
    return null;
  };
  return {
    value: (form, field) => shownValue(field, given.get(fieldKey(form.id, field.name))),
    change: (form, name, value) => {
      const key = fieldKey(form, name);
      setGiven((now) => new Map(now).set(key, value));
      setErrors((now) => without(now, key));
    },
    error: (form, name) => errors.get(fieldKey(form, name)),
    submit: (form, also) =>
      check([form], false, (key) => (also && key === fieldKey(form.id, also.name) ? also.value : given.get(key))),
    loose: () =>
      check(
        forms.filter((f) => f.submit === undefined),
        true,
      ),
    focus,
    focused: () => setFocus(null),
  };
}
