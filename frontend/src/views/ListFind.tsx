// The find over a list (design board 50): a field in the search look, the
// filters that fit the list as Pickers, and each filter that is on as a
// chip in the field, its cross taking it off. Ctrl K puts the focus in the
// field. When nothing matches, NoMatch takes the list's place: what was
// looked for, what the filters keep, and "Clear the find".

import type { ComponentChildren, JSX } from "preact";
import { useRef, useState } from "preact/hooks";
import { t } from "../i18n";
import { Chip, EmptyState, Field, Menu, Picker, type IconName, type MenuEntry } from "../ui";
import { useWindowKey } from "../ui/windowKey";
import { Popover } from "./Popover";

/** One choice of a filter. */
export interface FilterOption {
  value: string;
  /** In the menu and the picker. */
  label: string;
  /** In the chip, when it says more than the label ("10 to 99 files"); the label otherwise. */
  chip?: string;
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
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLSpanElement>(null);
  const at = (): { x: number; y: number } => {
    const r = box.current?.getBoundingClientRect();
    return { x: r?.left ?? 0, y: r?.bottom ?? 0 };
  };
  const items = filter.options.map((o): MenuEntry<string> => ({
    value: o.value,
    label: o.label,
    active: o.value === filter.value,
  }));
  const pick = (value: string): void => {
    setOpen(false);
    filter.onChange(value);
  };
  return (
    <span ref={box}>
      <Picker
        label={filter.label}
        value={chosenOf(filter)?.label ?? filter.options[0]?.label ?? ""}
        mono={filter.mono ?? false}
        expanded={open}
        onClick={() => setOpen(!open)}
      />
      {open ? (
        <Popover at={at()} onClose={() => setOpen(false)}>
          <Menu autoFocus aria-label={filter.label} items={items} onSelect={pick} onClose={() => setOpen(false)} />
        </Popover>
      ) : null}
    </span>
  );
}

export interface NoMatchProps {
  /** "No tag matches "xyz"", or what the filters leave empty. */
  title: string;
  /** What the find looks at, with the filters on. */
  children: ComponentChildren;
  icon?: IconName;
  /** Empties the field and keeps the filters; no button while the field is empty. */
  onClear?: () => void;
}

/** Nothing matches, in the list's place: what was looked for, and "Clear the find". */
export function NoMatch({ title, children, icon = "search", onClear }: NoMatchProps): JSX.Element {
  return (
    <EmptyState
      plain
      icon={icon}
      title={title}
      {...(onClear ? { action: t("list.clearFind"), onAction: onClear } : {})}
    >
      {children}
    </EmptyState>
  );
}
