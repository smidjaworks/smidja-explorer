// The find over a list (design board 50): a field in the search look, the
// filters that fit the list as Pickers, and each filter that is on as a
// chip in the field, its cross taking it off. Ctrl K puts the focus in the
// field. When nothing matches, the list's Table says so under its header,
// with "Clear the find".

import type { ComponentChildren, JSX } from "preact";
import { useRef } from "preact/hooks";
import { t } from "../i18n";
import { Chip, Field, type MenuEntry, MenuButton } from "../ui";
import { useWindowKey } from "../ui/windowKey";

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

export interface ListFindProps {
  /** What the field finds, as its label and placeholder. */
  label: string;
  text: string;
  onText: (text: string) => void;
  filters: readonly FindFilter[];
  /** More controls after the pickers, such as a switch of kinds. */
  children?: ComponentChildren;
}

/** Ctrl K and nothing else. */
const isFindKey = (e: KeyboardEvent): boolean =>
  e.ctrlKey && !e.altKey && !e.shiftKey && !e.metaKey && e.key.toLowerCase() === "k";

/** The find field with the filters on as chips, and a picker per filter; Ctrl K goes to the field. */
export function ListFind({ label, text, onText, filters, children }: ListFindProps): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  useWindowKey((e) => {
    if (e.defaultPrevented || !isFindKey(e)) return;
    e.preventDefault();
    box.current?.querySelector<HTMLInputElement>("input")?.focus();
  });
  return (
    <div class="list-find" ref={box}>
      <span class="list-find__field">
        <Field
          search
          aria-label={label}
          placeholder={label}
          spellcheck={false}
          keyHint={t("list.findKey")}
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
