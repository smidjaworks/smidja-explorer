// The find over a list (design board 50): a field in the search look, the
// filters that fit the list as Pickers, and each filter that is on as a
// chip in the field, its cross taking it off. The tab's `find` command
// (Ctrl K) puts the focus in the field. When nothing matches, the list's Table says so under its header,
// with "Clear the find".

import type { ComponentChildren, JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import { hintOf } from "../commandtext";
import { t } from "../i18n";
import { commandFor } from "../keymap";
import { findWanted, wantFind } from "../listfind";
import { Chip, Field, type MenuEntry, MenuButton } from "../ui";
import { useWindowKey } from "../ui/windowKey";
import { takeFocus } from "../ui/focus";

/** One choice of a filter. */
export interface FilterOption {
  value: string;
  /** In the menu and the picker. */
  label: string;
  /** In the chip, when it says more than the label ("10 to 99 files"); the label otherwise. */
  chip?: string;
  /** Starts a part of the menu: a line above it. */
  divided?: boolean;
}

/** One filter of a list: a picker of its choices. */
export interface FindFilter {
  /** Shown before the value, such as Kind. */
  label: string;
  /** The choice in force; "" for none. */
  value: string;
  /** The choices; the one of value "" is "any" and shows no chip. */
  options: readonly FilterOption[];
  onChange: (value: string) => void;
  /** Set the value in mono type, for paths. */
  mono?: boolean;
}

/** The tabs whose list has a find, each with its command `find` (Ctrl K). */
export type ListFindScope = "dupes" | "review" | "sequences" | "tagManager" | "faces";

export interface ListFindProps {
  /** The tab the list is in: its `find` command puts the focus in the field. */
  scope: ListFindScope;
  /** What the field finds, as its label and placeholder. */
  label: string;
  text: string;
  onText: (text: string) => void;
  filters: readonly FindFilter[];
  /** More controls after the pickers, such as a switch of kinds. */
  children?: ComponentChildren;
}

/** The find field with the filters on as chips, and a picker per filter; the tab's `find` (Ctrl K) goes to the field, from anywhere, its fields too. */
export function ListFind({ scope, label, text, onText, filters, children }: ListFindProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const wanted = findWanted.value;
  const atMount = useRef(wanted); // asked before it was drawn: not for it
  useEffect(() => {
    if (wanted !== atMount.current) takeFocus(box.current?.querySelector<HTMLInputElement>("input"));
  }, [wanted]);
  useWindowKey((e) => {
    if (e.defaultPrevented || commandFor(scope, e) !== "find") return;
    e.preventDefault();
    wantFind(); // what the tab's own `find` does
  });
  return (
    <div class="list-find" ref={box}>
      <span class="list-find__field">
        <Field
          search
          aria-label={label}
          placeholder={label}
          spellcheck={false}
          keyHint={hintOf(scope, "find") ?? ""}
          value={text}
          onChange={onText}
        >
          {filters.map((f) => (
            <FilterChip key={f.label} filter={f} />
          ))}
        </Field>
      </span>
      {filters.map((f) => (
        <FilterPicker key={f.label} filter={f} />
      ))}
      {children}
    </div>
  );
}

/** The choice of a filter in force, if any. */
const chosenOf = (f: FindFilter): FilterOption | undefined =>
  f.value === "" ? undefined : f.options.find((o) => o.value === f.value);

export interface FilterProps {
  filter: FindFilter;
}

/** A filter that is on, as a chip in the field; its cross takes it off. Nothing while it is off. */
function FilterChip({ filter }: FilterProps): JSX.Element | null {
  const on = chosenOf(filter);
  if (!on) return null;
  const name = on.chip ?? on.label;
  return (
    <Chip variant="filter" removeLabel={t("list.filter.off", { name })} onRemove={() => filter.onChange("")}>
      {name}
    </Chip>
  );
}

/** A filter's picker: its label and choice, and the menu of its choices under it. */
function FilterPicker({ filter }: FilterProps): JSX.Element {
  const items = filter.options.flatMap((o): MenuEntry<string>[] => {
    const item: MenuEntry<string> = { value: o.value, label: o.label, checked: o.value === filter.value };
    return o.divided === true ? ["-", item] : [item];
  });
  return (
    <MenuButton
      label={filter.label}
      value={chosenOf(filter)?.label ?? filter.options[0]?.label ?? ""}
      mono={filter.mono ?? false}
      items={items}
      onSelect={filter.onChange}
    />
  );
}
