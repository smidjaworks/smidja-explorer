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

import type { ComponentChildren, JSX, RefObject } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import type { Tag, TagKind } from "../api";
import { formatNumber, t } from "../i18n";
import { hintOf } from "../commandtext";
import { shownTagName } from "../shipped";
import * as tagging from "../tagging";
import { pictureOf } from "../tagpicture";
import { chooseOffer, fromCompletion, type Choice, type NewTag, type Offer } from "../tagfield";
import { Field, Floating, Menu, type IconName, type MenuEntry } from "../ui";
import { useFoot } from "./fieldFoot";
import { useLatestRead } from "./useLatestRead";
import { kindName, kindWord } from "./kindText";
import { tipOf } from "../tagcontext";
import { takeFocus } from "../ui/focus";
import { keepComposing } from "../ui/keys";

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
  /** T puts the cursor here, and the field says so: the viewer's tag field alone. */
  takesT?: boolean;
  /** A field that chooses: the last line for the name typed, under a divider, or null when none is offered. Choosing it gives onAdd the name. */
  newRow?: (name: string) => NewRow | null;
  /** The line under the field, as a form's field has it (an extension's form): its hint, or its error in its place. */
  hint?: string;
  error?: string;
}

/** The last line of a field that chooses, for a name no tag has (board 49). */
export interface NewRow {
  label: string;
  hint?: string;
}

/** One line for a tag: its picture (board 230), its name, the other name that found it, its kind and how many files carry it. */
function tagLine(tag: Tag, text: string): MenuEntry<Choice> {
  const alias = tagging.aliasHolding(tag, text.slice(text.indexOf(":") + 1));
  return {
    value: tag.id,
    label: alias ? t("tags.alsoNamed", { name: shownTagName(tag), alias }) : shownTagName(tag),
    hint: t("tags.kindAndCount", { kind: kindName(tag.type), count: formatNumber(tag.count) }),
    picture: pictureOf(tag),
    ...tipOf(tag),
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

/** What a field that chooses offers besides the vocabulary: one kind only, or one kind first. */
interface Choosing {
  allowNew: boolean;
  only: TagKind | undefined;
  first: TagKind | undefined;
}

const NOTHING: Offer = { tags: [], others: 0, newTag: null, first: undefined };

/** What the field offers for the text: Go's answer for a field that adds, the vocabulary for one that chooses. */
function useOffer(text: string, on: ReadonlySet<number>, { allowNew, only, first }: Choosing): Offer {
  const asked = allowNew && text.trim() !== "";
  const answer = useLatestRead(text, asked ? () => tagging.completeTag(text) : null);
  const vocabulary = tagging.vocabulary.value;
  if (text.trim() === "") return NOTHING;
  if (!allowNew) return chooseOffer(text, vocabulary, on, { ...(only ? { only } : {}), ...(first ? { first } : {}) });
  return answer && answer.key === text ? fromCompletion(answer.value, vocabulary, on) : NOTHING;
}

/** Go's offer for the text at Enter; null when Go refused, which the window's problem line says. */
async function completedOffer(typed: string, on: ReadonlySet<number>): Promise<Offer | null> {
  const got = await tagging.completeNow(typed);
  return got ? fromCompletion(got, tagging.vocabulary.value, on) : null;
}

/** What the field holds: the text, its offer, the row of a name no tag has, and the choice of a line. */
interface Typing {
  text: string;
  setText: (text: string) => void;
  offer: Offer;
  row: NewRow | null;
  choose: (pick: Choice, from?: Offer, typed?: string) => void;
}

/** The text typed, what it offers, and the choice of a line, which empties the field, unless more was typed since, and keeps the cursor in it. */
function useTyping(
  on: ReadonlySet<number>,
  choosing: Choosing,
  newRow: TagFieldProps["newRow"],
  onAdd: TagFieldProps["onAdd"],
  input: () => HTMLInputElement | null,
): Typing {
  const [text, setText] = useState("");
  const offer = useOffer(text, on, choosing);
  const named = typedName(text);
  const row = !choosing.allowNew && newRow && named !== "" ? newRow(named) : null;
  const choose = (pick: Choice, from: Offer = offer, typed: string = text): void => {
    const name = choosing.allowNew ? typed : typedName(typed);
    const tag = pick === "new" ? name : (from.tags.find((x) => x.id === pick) ?? tagging.tagById(pick));
    setText((now) => (now === typed ? "" : now)); // typed on since Enter: the next tag
    takeFocus(input());
    if (tag !== undefined && tag !== "") onAdd(tag);
  };
  return { text, setText, offer, row, choose };
}

/** Enter: the first line of a field that chooses; for one that adds, Go's offer for the text as it is now. */
async function enterIn(
  { text, offer, row, choose }: Typing,
  allowNew: boolean,
  on: ReadonlySet<number>,
): Promise<void> {
  if (!allowNew) {
    const first = offer.first ?? (row ? "new" : undefined);
    if (first !== undefined) choose(first);
    return;
  }
  const fresh = await completedOffer(text, on);
  if (fresh?.first !== undefined) choose(fresh.first, fresh, text);
}

/** The field and, while something is typed, its list. */
export function TagField({
  on,
  onAdd,
  onEmptyBackspace,
  autoFocus = false,
  placeholder,
  label,
  labelShown = false,
  icon = "plus",
  children,
  allowNew = true,
  only,
  first,
  newRow,
  takesT = false,
  hint,
  error,
}: TagFieldProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const input = (): HTMLInputElement | null => box.current?.querySelector("input") ?? null;
  useCursor(input, autoFocus, takesT);
  const typing = useTyping(on, { allowNew, only, first }, newRow, onAdd, input);
  const { text, setText } = typing;
  const name = label ?? t("tags.add");
  const onKey = (event: KeyboardEvent): void => {
    if (!(event.target instanceof HTMLInputElement) || keepComposing(event)) return;
    const enter = (): void => void enterIn(typing, allowNew, on);
    keyInField(event, { text, enter, clear: () => setText(""), onEmptyBackspace });
    if (event.key === "ArrowDown") takeFocus(box.current?.querySelector<HTMLElement>('.ap-menu [tabindex="0"]'));
  };
  return (
    <div class="tag-field" ref={box} onKeyDown={onKey}>
      <Field
        {...(labelShown ? { label: name } : { "aria-label": name })}
        placeholder={placeholder ?? (allowNew ? t("tags.addPlaceholder") : t("tags.add"))}
        icon={icon}
        keyHint={takesT ? (hintOf("viewer", "tag") ?? "") : ""}
        spellcheck={false}
        value={text}
        onChange={setText}
        {...(hint ? { hint } : {})}
        {...(error ? { error } : {})}
      >
        {children}
      </Field>
      <OfferMenu box={box} label={name} typing={typing} onClose={() => takeFocus(input())} />
    </div>
  );
}

export interface OfferMenuProps {
  /** The field's box: the list floats at its foot. */
  box: RefObject<HTMLDivElement | null>;
  label: string;
  typing: Typing;
  /** Escape in the list: the cursor goes back to the field. */
  onClose: () => void;
}

/** The list under the field while something is typed; a press outside hides it until the text changes. */
function OfferMenu({ box, label, typing, onClose }: OfferMenuProps): JSX.Element | null {
  const { text, offer, row, choose } = typing;
  const [hiddenFor, setHiddenFor] = useState<string | null>(null);
  const foot = useFoot(box);
  const items = lines(text, offer, row);
  if (items.length === 0 || hiddenFor === text) return null;
  return (
    <Floating at={foot.at} width={foot.width} onClose={() => setHiddenFor(text)} passThrough>
      <Menu aria-label={label} items={items} onSelect={(pick) => choose(pick)} onClose={onClose} />
    </Floating>
  );
}

/** The field takes the cursor when it appears with autoFocus, and, when it takes T, on every T pressed while it is on screen. */
function useCursor(input: () => HTMLInputElement | null, autoFocus: boolean, takesT: boolean): void {
  const wanted = tagging.fieldWanted.value;
  const seen = useRef(wanted);
  useEffect(() => {
    if (autoFocus) takeFocus(input());
  }, []);
  useEffect(() => {
    if (!takesT || wanted === seen.current) return;
    seen.current = wanted;
    takeFocus(input());
  }, [wanted]);
}

interface FieldKeys {
  text: string;
  /** Adds what Enter adds: the tag matched, else the first line, else the new tag. */
  enter: () => void;
  clear: () => void;
  onEmptyBackspace: (() => void) | undefined;
}

/** Enter adds; Escape empties the field, and leaves it when it is empty; Backspace in it empty takes back what the field's owner says, once a press: a held key does not go on. */
function keyInField(event: KeyboardEvent, keys: FieldKeys): void {
  const empty = keys.text.trim() === "";
  if (event.key === "Enter" && !empty) {
    event.preventDefault();
    keys.enter();
  } else if (event.key === "Escape" && !empty) {
    event.preventDefault();
    keys.clear();
  } else if (event.key === "Backspace" && keys.text === "" && !event.repeat) {
    keys.onEmptyBackspace?.();
  }
}
