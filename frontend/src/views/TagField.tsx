// The field that adds a tag (design board 26): what is typed is looked for
// in the names and aliases of the tags, most used first, and the last line
// of the list makes a new tag. Enter adds and keeps the cursor for the next
// one. The viewer's panel and the tag editor both use it.

import type { JSX } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import type { Tag } from "../api";
import { formatNumber, t } from "../i18n";
import * as tagging from "../tagging";
import { Field, Menu, type MenuEntry } from "../ui";

export interface TagFieldProps {
  /** The tags already on, which the list leaves out. */
  on: ReadonlySet<number>;
  /** Called with the tag chosen, or with the name of a new one. */
  onAdd: (tag: Tag | string) => void;
  /** Backspace in the empty field. */
  onEmptyBackspace?: () => void;
  /** Takes the cursor when it appears. */
  autoFocus?: boolean;
  /** The text in the empty field. Default: Add a tag. */
  placeholder?: string;
  /** The last line of the list makes a new tag. Off where only an existing tag can be chosen. */
  allowNew?: boolean;
}

/** What a line of the list stands for: a tag by its ID, or "new". */
type Choice = number | "new";

/** The kind of a tag, in words. */
export const kindName = (type: string): string => {
  switch (type) {
    case "character":
      return t("tags.kind.character");
    case "series":
      return t("tags.kind.series");
    case "artist":
      return t("tags.kind.artist");
    case "medium":
      return t("tags.kind.medium");
    case "subject":
      return t("tags.kind.subject");
    default:
      return t("tags.kind.general");
  }
};

/** One line for a tag: its name, the alias that found it, its kind and how many files carry it. */
function tagLine(tag: Tag, text: string): MenuEntry<Choice> {
  const alias = tagging.aliasHolding(tag, text);
  return {
    value: tag.id,
    label: alias ? t("tags.alsoNamed", { name: tag.name, alias }) : tag.name,
    hint: t("tags.kindAndCount", { kind: kindName(tag.type), count: formatNumber(tag.count) }),
  };
}

/** The list under the field: the tags found, then the line that makes a new one unless the text names a tag. */
function lines(text: string, found: readonly Tag[], allowNew: boolean): MenuEntry<Choice>[] {
  const out = found.map((tag) => tagLine(tag, text));
  if (!allowNew || tagging.named(text, tagging.vocabulary.value)) return out;
  const name = text.trim().replace(/\s+/g, " ");
  const divider: MenuEntry<Choice>[] = out.length > 0 ? ["-"] : [];
  return [...out, ...divider, { value: "new", label: t("tags.new", { name }), hint: kindName("general") }];
}

/** The field and, while something is typed, its list. */
export function TagField({
  on,
  onAdd,
  onEmptyBackspace,
  autoFocus = false,
  placeholder,
  allowNew = true,
}: TagFieldProps): JSX.Element {
  const [text, setText] = useState("");
  const box = useRef<HTMLDivElement>(null);
  const input = (): HTMLInputElement | null => box.current?.querySelector("input") ?? null;
  useCursor(input, autoFocus);
  const found = tagging.offered(text, tagging.vocabulary.value, on);
  const items = text.trim() === "" ? [] : lines(text, found, allowNew);
  const choose = (pick: Choice): void => {
    const tag = pick === "new" ? text : found.find((x) => x.id === pick);
    setText("");
    input()?.focus();
    if (tag !== undefined && tag !== "") onAdd(tag);
  };
  const onKey = (event: KeyboardEvent): void => {
    if (!(event.target instanceof HTMLInputElement)) return;
    const first: Choice | undefined = found[0]?.id ?? (allowNew ? "new" : undefined);
    keyInField(event, { text, first, choose, clear: () => setText(""), onEmptyBackspace });
    if (event.key === "ArrowDown") box.current?.querySelector<HTMLElement>('.ap-menu [tabindex="0"]')?.focus();
  };
  return (
    <div class="tag-field" ref={box} onKeyDown={onKey}>
      <Field
        aria-label={t("tags.add")}
        placeholder={placeholder ?? t("tags.add")}
        icon="plus"
        keyHint={t("key.tag")}
        spellcheck={false}
        value={text}
        onChange={setText}
      />
      {items.length > 0 ? (
        <Menu aria-label={t("tags.add")} items={items} onSelect={choose} onClose={() => input()?.focus()} />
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
  /** What Enter adds; nothing when the list is empty. */
  first: Choice | undefined;
  choose: (pick: Choice) => void;
  clear: () => void;
  onEmptyBackspace: (() => void) | undefined;
}

/** Enter adds the first line; Escape empties the field, and leaves it when it is empty; Backspace in it empty takes a tag off. */
function keyInField(event: KeyboardEvent, keys: FieldKeys): void {
  const empty = keys.text.trim() === "";
  if (event.key === "Enter" && !empty) {
    event.preventDefault();
    if (keys.first !== undefined) keys.choose(keys.first);
  } else if (event.key === "Escape" && !empty) {
    event.preventDefault();
    keys.clear();
  } else if (event.key === "Backspace" && keys.text === "") {
    keys.onEmptyBackspace?.();
  }
}
