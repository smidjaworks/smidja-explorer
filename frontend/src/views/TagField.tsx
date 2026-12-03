// The field that adds a tag (design boards 24, 26 and 39, ADR 0049 §6):
// what is typed is read by Go, kind prefix and all (tagfield.ts), and the
// list shows the tags found, each with its kind, and as its last line the
// new tag Enter makes, of the kind the prefix names ("New artist tag
// “shenhe”"). Enter adds and keeps the cursor for the next one. A field
// that only chooses an existing tag (allowNew off) matches the vocabulary,
// of one kind (`only`) or with one kind first (`first`), the others under
// a divider; its last line may offer something for a name no tag has
// (`newRow`, board 49), and choosing it gives onAdd the name typed. The
// viewer's panel, the tag editor, Review, the tag manager and a look-alike
// group (board 64, with its tags as chips in the field) use it. The list
// floats over what is below, at the field's foot, so nothing under the field
// moves while one types (round C); a press outside hides it until the text
// changes.

import type { ComponentChildren, JSX } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import * as api from "../api";
import type { Tag, TagKind } from "../api";
import { formatNumber, t } from "../i18n";
import { latest } from "../latest";
import * as tagging from "../tagging";
import { chooseOffer, fromCompletion, type Choice, type NewTag, type Offer } from "../tagfield";
import { Field, Floating, Menu, type IconName, type MenuEntry } from "../ui";
import { useFoot } from "./fieldFoot";
import { kindName, kindWord } from "./kindText";

export interface TagFieldProps {
  /** The tags already on, which the list leaves out. */
  on: ReadonlySet<number>;
  /** Called with the tag chosen, or with the text typed for a new one (Go reads its prefix). */
  onAdd: (tag: Tag | string) => void;
  /** Backspace in the empty field. */
  onEmptyBackspace?: () => void;
  /** Takes the cursor when it appears. */
  autoFocus?: boolean;
  /** The text in the empty field. Default: Add a tag, or kind:name. */
  placeholder?: string;
  /** Names the field. Default: Add a tag. */
  label?: string;
  /** Shows the name above the field, as a field's label, rather than only naming it. */
  labelShown?: boolean;
  /** The icon at the left edge. Default plus. */
  icon?: IconName;
  /** Chips inside the field before the text: the tags taken so far (board 64). */
  children?: ComponentChildren;
  /** The last line of the list makes a new tag. Off where only an existing tag can be chosen. */
  allowNew?: boolean;
  /** Only tags of this kind are offered (a field that chooses). */
  only?: TagKind;
  /** Tags of this kind come first, the others under a divider with their kind (a field that chooses). */
  first?: TagKind;
  /** A field that chooses: the last line for the name typed, under a divider, or null when none is offered. Choosing it gives onAdd the name. */
  newRow?: (name: string) => NewRow | null;
}

/** The last line of a field that chooses, for a name no tag has (board 49). */
export interface NewRow {
  label: string;
  hint?: string;
}

/** One line for a tag: its name, the other name that found it, its kind and how many files carry it. */
function tagLine(tag: Tag, text: string): MenuEntry<Choice> {
  const alias = tagging.aliasHolding(tag, text.slice(text.indexOf(":") + 1));
  return {
    value: tag.id,
    label: alias ? t("tags.alsoNamed", { name: tag.name, alias }) : tag.name,
    hint: t("tags.kindAndCount", { kind: kindName(tag.type), count: formatNumber(tag.count) }),
  };
}

/** The last line: the new tag Enter makes, of the kind the prefix named or General. */
const newLine = (n: NewTag): MenuEntry<Choice> => ({
  value: "new",
  label:
    n.kind === "" ? t("tags.new", { name: n.name }) : t("tags.newOfKind", { kind: kindWord(n.kind), name: n.name }),
  hint: kindName(n.kind || "general"),
});

/** The list under the field: the tags found, a divider before those of other kinds, then the new tag or the row of a field that chooses. */
function lines(text: string, offer: Offer, row: NewRow | null): MenuEntry<Choice>[] {
  const out: MenuEntry<Choice>[] = [];
  offer.tags.forEach((tag, i) => {
    if (i === offer.others && i > 0) out.push("-");
    out.push(tagLine(tag, text));
  });
  const last = offer.newTag ? newLine(offer.newTag) : row ? { value: "new" as const, ...row } : null;
  if (!last) return out;
  return [...out, ...(out.length > 0 ? (["-"] as const) : []), last];
}

/** The name typed in a field that chooses, as the row of a name no tag has takes it: one space between words. */
const typedName = (text: string): string => text.trim().replace(/\s+/g, " ");

/** What the field offers for the text: Go's answer for a field that adds, the vocabulary for one that chooses. */
function useOffer(text: string, on: ReadonlySet<number>, props: TagFieldProps): Offer {
  const typed = props.allowNew !== false;
  const [answer, setAnswer] = useState<{ text: string; c: api.TagCompletion } | null>(null);
  const reads = useRef(latest());
  useEffect(() => {
    if (!typed || text.trim() === "") return;
    void reads.current.read(
      () => api.completeTag(text),
      (c) => setAnswer({ text, c }),
      () => undefined,
    );
  }, [text, typed]);
  const vocabulary = tagging.vocabulary.value;
  if (text.trim() === "") return { tags: [], others: 0, newTag: null, first: undefined };
  if (!typed)
    return chooseOffer(text, vocabulary, on, {
      ...(props.only ? { only: props.only } : {}),
      ...(props.first ? { first: props.first } : {}),
    });
  return answer && answer.text === text
    ? fromCompletion(answer.c, vocabulary, on)
    : { tags: [], others: 0, newTag: null, first: undefined };
}

/** Go's offer for the text at Enter; null when Go refused, which the window's problem line says. */
async function completedOffer(typed: string, on: ReadonlySet<number>): Promise<Offer | null> {
  const got = await tagging.completeNow(typed);
  return got ? fromCompletion(got, tagging.vocabulary.value, on) : null;
}

/** The field and, while something is typed, its list. */
export function TagField(props: TagFieldProps): JSX.Element {
  const { on, onAdd, onEmptyBackspace, autoFocus = false, placeholder, label, allowNew = true } = props;
  const { labelShown = false, icon = "plus", children } = props;
  const [text, setText] = useState("");
  const [hiddenFor, setHiddenFor] = useState<string | null>(null);
  const box = useRef<HTMLDivElement>(null);
  const input = (): HTMLInputElement | null => box.current?.querySelector("input") ?? null;
  useCursor(input, autoFocus);
  const foot = useFoot(box);
  const offer = useOffer(text, on, props);
  const row = !allowNew && props.newRow && typedName(text) !== "" ? props.newRow(typedName(text)) : null;
  const items = lines(text, offer, row);
  const choose = (pick: Choice, from: Offer = offer, typed: string = text): void => {
    const named = allowNew ? typed : typedName(typed);
    const tag = pick === "new" ? named : (from.tags.find((x) => x.id === pick) ?? tagging.tagById(pick));
    setText("");
    input()?.focus();
    if (tag !== undefined && tag !== "") onAdd(tag);
  };
  const enter = async (): Promise<void> => {
    if (!allowNew) {
      const first = offer.first ?? (row ? "new" : undefined);
      if (first !== undefined) choose(first);
      return;
    }
    const typed = text;
    const fresh = await completedOffer(typed, on);
    if (fresh?.first !== undefined) choose(fresh.first, fresh, typed);
  };
  const onKey = (event: KeyboardEvent): void => {
    if (!(event.target instanceof HTMLInputElement)) return;
    keyInField(event, { text, enter: () => void enter(), clear: () => setText(""), onEmptyBackspace });
    if (event.key === "ArrowDown") box.current?.querySelector<HTMLElement>('.ap-menu [tabindex="0"]')?.focus();
  };
  return (
    <div class="tag-field" ref={box} onKeyDown={onKey}>
      <Field
        {...(labelShown ? { label: label ?? t("tags.add") } : { "aria-label": label ?? t("tags.add") })}
        placeholder={placeholder ?? (allowNew ? t("tags.addPlaceholder") : t("tags.add"))}
        icon={icon}
        keyHint={t("key.tag")}
        spellcheck={false}
        value={text}
        onChange={setText}
      >
        {children}
      </Field>
      {items.length > 0 && hiddenFor !== text ? (
        <Floating at={foot.at} width={foot.width} onClose={() => setHiddenFor(text)} passThrough>
          <Menu
            aria-label={label ?? t("tags.add")}
            items={items}
            onSelect={(pick) => choose(pick)}
            onClose={() => input()?.focus()}
          />
        </Floating>
      ) : null}
    </div>
  );
}

/** The field takes the cursor when it appears with autoFocus, and on every T pressed while it is on screen. */
function useCursor(input: () => HTMLInputElement | null, autoFocus: boolean): void {
  const wanted = tagging.fieldWanted.value;
  const seen = useRef(wanted);
  useEffect(() => {
    if (autoFocus) input()?.focus();
  }, []);
  useEffect(() => {
    if (wanted === seen.current) return;
    seen.current = wanted;
    input()?.focus();
  }, [wanted]);
}

interface FieldKeys {
  text: string;
  /** Adds what Enter adds: the tag matched, else the first line, else the new tag. */
  enter: () => void;
  clear: () => void;
  onEmptyBackspace: (() => void) | undefined;
}

/** Enter adds; Escape empties the field, and leaves it when it is empty; Backspace in it empty takes a tag off. */
function keyInField(event: KeyboardEvent, keys: FieldKeys): void {
  const empty = keys.text.trim() === "";
  if (event.key === "Enter" && !empty) {
    event.preventDefault();
    keys.enter();
  } else if (event.key === "Escape" && !empty) {
    event.preventDefault();
    keys.clear();
  } else if (event.key === "Backspace" && keys.text === "") {
    keys.onEmptyBackspace?.();
  }
}
