// The keyboard help (design board 13): ? opens it anywhere, Escape closes it.
// Six groups of keys and a field that finds a shortcut by what it does or
// by its key.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import { t } from "../i18n";
import * as help from "../keyhelp";
import { isTyping } from "../keymap";
import { Badge, Field, useModal } from "../ui";
import { questionOpen } from "./takesKeys";

export interface KeyGroupProps {
  group: help.Found;
}

/** What a row does and its key, as the search reads them. */
const texts = (row: help.Row): readonly string[] => [t(`help.${row}`), t(`help.${row}.key`)];

/** ? opens or closes the help, unless the keys go into a text or a question is asked. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || event.key !== "?" || event.ctrlKey || event.altKey) return;
  if (isTyping(event.target) || questionOpen()) return;
  event.preventDefault();
  help.toggle();
}

/** The ? key, on every screen. */
export function useHelpKey(): void {
  useEffect(() => {
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);
}

/** One group: its title, then each thing and its key. */
function KeyGroup({ group }: KeyGroupProps): JSX.Element {
  return (
    <div class="keys-help__group">
      <span class="keys-help__title">{t(`help.group.${group.id}`)}</span>
      {group.rows.map((row) => (
        <div key={row} class="keys-help__row">
          <span>{t(`help.${row}`)}</span>
          <Badge variant="key">{t(`help.${row}.key`)}</Badge>
        </div>
      ))}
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
  const found = help.matching(search, texts);
  const escape = (event: Event): void => {
    event.preventDefault();
    help.hide();
  };
  return (
    <dialog ref={dialog} class="ap-dialog keys-help" aria-label={t("help.title")} onCancel={escape}>
      <div class="keys-help__head">
        <span class="keys-help__heading">{t("help.title")}</span>
        <span class="keys-help__mute">{t("help.how")}</span>
        <div class="keys-help__search">
          <Field
            search
            aria-label={t("help.search")}
            placeholder={t("help.search")}
            value={search}
            onChange={setSearch}
          />
        </div>
      </div>
      {found.length > 0 ? (
        <div class="keys-help__groups">
          {found.map((group) => (
            <KeyGroup key={group.id} group={group} />
          ))}
        </div>
      ) : (
        <span class="keys-help__mute">{t("help.none")}</span>
      )}
      <span class="keys-help__mute">{t("help.note")}</span>
    </dialog>
  );
}
