// The keyboard help (design board 13): ? opens it anywhere, Escape closes it.
// Six groups of keys and a field that finds a shortcut by what it does or
// by its key.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { t } from "../i18n";
import * as help from "../keyhelp";
import { isTyping } from "../keymap";
import { Badge, Field, useModal, useWindowKey } from "../ui";
import { questionAsked } from "./takesKeys";

export interface KeyGroupProps {
  group: help.Found;
}

/** What a row does and its key, as the search reads them. */
const texts = (row: help.Row): readonly string[] => [t(`help.${row}`), t(`key.${row}`)];

/** ? opens or closes the help, unless the keys go into a text or a question is asked. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || event.key !== "?" || event.ctrlKey || event.altKey) return;
  if (isTyping(event.target) || questionAsked()) return;
  event.preventDefault();
  help.toggle();
}

/** The ? key, on every screen. */
export function useHelpKey(): void {
  useWindowKey(onKey);
}

/** One group: its title, then each thing and its key. */
function KeyGroup({ group }: KeyGroupProps): JSX.Element {
  return (
    <div class="keys-help__group">
      <span class="keys-help__title">{t(`help.group.${group.id}`)}</span>
      {group.rows.map((row) => (
        <div key={row} class="keys-help__row">
          <span>{t(`help.${row}`)}</span>
          <Badge variant="key">{t(`key.${row}`)}</Badge>
        </div>
      ))}
    </div>
  );
}

export interface KeyGroupsProps {
  /** What the field holds: only the rows whose texts hold it are shown. */
  search: string;
  /** Lays the groups out for the width of a settings section rather than the overlay's. */
  narrow?: boolean;
}

/** The groups of keys a search leaves, or a line saying none is left. */
export function KeyGroups({ search, narrow = false }: KeyGroupsProps): JSX.Element {
  const found = help.matching(search, texts);
  if (found.length === 0) return <span class="keys-help__mute">{t("help.none")}</span>;
  return (
    <div class={narrow ? "keys-help__groups keys-help__groups--narrow" : "keys-help__groups"}>
      {found.map((group) => (
        <KeyGroup key={group.id} group={group} />
      ))}
    </div>
  );
}

export interface KeySearchProps {
  value: string;
  onChange: (value: string) => void;
}

/** The field that finds a shortcut by what it does or by its key. */
export function KeySearch({ value, onChange }: KeySearchProps): JSX.Element {
  return (
    <div class="keys-help__search">
      <Field search aria-label={t("help.search")} placeholder={t("help.search")} value={value} onChange={onChange} />
    </div>
  );
}

/** The help over the window, or nothing while it is closed. */
export function KeysHelp(): JSX.Element | null {
  useHelpKey();
  return help.open.value ? <OpenHelp /> : null;
}

/** The open help: the head with the search, the groups, the note under them. */
function OpenHelp(): JSX.Element {
  const dialog = useModal();
  const [search, setSearch] = useState("");
  const escape = (event: Event): void => {
    event.preventDefault();
    help.hide();
  };
  return (
    <dialog ref={dialog} class="ap-dialog keys-help" aria-label={t("help.title")} onCancel={escape}>
      <div class="keys-help__head">
        <span class="keys-help__heading">{t("help.title")}</span>
        <span class="keys-help__mute">{t("help.how")}</span>
        <KeySearch value={search} onChange={setSearch} />
      </div>
      <KeyGroups search={search} />
      <span class="keys-help__mute">{t("help.note")}</span>
    </dialog>
  );
}
