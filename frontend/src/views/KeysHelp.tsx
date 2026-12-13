// The keyboard help (design board 13): ? opens it anywhere, Escape closes it.
// The groups of keys, the drags of the mouse after them (board 104), each
// tool's keys from the registry, and a field that finds a shortcut by what
// it does or by its key.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { handle, run } from "../commands";
import { keysText } from "../commandtext";
import { formatKey, t } from "../i18n";
import * as help from "../keyhelp";
import { commandFor, isTyping } from "../keymap";
import { GUIDE_KEYS } from "../guidelinks";
import { openGuide } from "../tabs";
import { Button, Dialog, Field, Heading, KeyHints, useWindowKey, type KeyHint } from "../ui";
import { questionAsked } from "./takesKeys";

/** The help's width: three groups side by side (board 13); the Dialog keeps it inside the window. */
const HELP_WIDTH = 1040;

export interface KeyGroupProps {
  group: help.Found;
}

/** The keys of a row as text: from the registry's bindings, or the catalogue's words for what no command has. */
export const keysOf = (row: help.HelpRow): string => (row.text === undefined ? keysText(row.keys) : t(row.text));

/** What a row does: its help text, or its command's label. */
const labelOf = (row: help.Row): string => ("label" in row ? t(row.label) : t(`help.${row.id}`));

/** A row's keys, one text each, any of which does it: the registry's bindings, or the catalogue's words. */
const keyList = (row: help.Row): string[] =>
  "text" in row && row.text !== undefined
    ? [t(row.text)]
    : row.keys.flatMap((key) => (typeof key === "string" ? [formatKey(key)] : key.map(formatKey)));

/** A row as KeyHints' table draws it: what it does, then its keys. */
export const hintOf = (row: help.Row): KeyHint => ({ keys: keyList(row), text: labelOf(row) });

/** A group's title: one of the board's groups, or a tool's. */
export const titleOf = (id: help.Found["id"]): string => {
  const tool = help.toolGroups.find((g) => g.id === id);
  return tool ? t(tool.title) : t(`help.group.${id}`);
};

/** What a row does and its key, as the search reads them. */
export const texts = (row: help.Row): readonly string[] => [labelOf(row), keysOf(row)];

handle("keysHelp", { toggle: help.toggle });

/** ? opens or closes the help, unless the keys go into a text or a question is asked. */
function onKey(event: KeyboardEvent): void {
  if (event.defaultPrevented || commandFor("keysHelp", event) !== "toggle") return;
  if (isTyping(event.target) || questionAsked()) return;
  event.preventDefault();
  run("keysHelp", "toggle");
}

/** The ? key, on every screen. */
export function useHelpKey(): void {
  useWindowKey(onKey);
}

export interface KeyTableProps {
  group: help.Found;
}

/** A group's keys as KeyHints' table: what each does at the left, its keys at the right, "or" between a choice. */
export function KeyTable({ group }: KeyTableProps): JSX.Element {
  return <KeyHints layout="table" or={t("help.or")} items={group.rows.map(hintOf)} aria-label={titleOf(group.id)} />;
}

/** One group: its title, then each thing and its keys. */
function KeyGroup({ group }: KeyGroupProps): JSX.Element {
  return (
    <div class="keys-help__group">
      <Heading level={3} flush title={titleOf(group.id)} />
      <KeyTable group={group} />
    </div>
  );
}

export interface KeyGroupsProps {
  /** What the field holds: only the rows whose texts hold it are shown. */
  search: string;
}

/** The groups of keys a search leaves, or a line saying none is left. */
function KeyGroups({ search }: KeyGroupsProps): JSX.Element {
  const found = help.matching(search, texts);
  if (found.length === 0) return <span class="keys-help__mute">{t("help.none")}</span>;
  return (
    <div class="keys-help__groups">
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

/** The one way on, to the guide's Keyboard shortcuts article (board 138, D6). */
function GuideFoot(): JSX.Element {
  const open = (): void => {
    help.hide();
    openGuide({ id: GUIDE_KEYS });
  };
  return (
    <span class="keys-help__guide">
      <span class="keys-help__mute">{t("help.guideFoot")}</span>
      <Button variant="plain" size="xs" icon="help" onClick={open}>
        {t("help.guideButton")}
      </Button>
    </span>
  );
}

/** The help over the window, or nothing while it is closed. */
export function KeysHelp(): JSX.Element | null {
  useHelpKey();
  return help.open.value ? <OpenHelp /> : null;
}

/** The open help: a wide Dialog with how to open it and the search, the groups, the note under them, and Close. */
function OpenHelp(): JSX.Element {
  const [search, setSearch] = useState("");
  return (
    <Dialog title={t("help.title")} width={HELP_WIDTH} cancel={t("help.close")} onCancel={help.hide}>
      <div class="keys-help">
        <div class="keys-help__head">
          <span class="keys-help__mute">{t("help.how")}</span>
          <KeySearch value={search} onChange={setSearch} />
        </div>
        <KeyGroups search={search} />
        <span class="keys-help__mute">{t("help.note")}</span>
        <GuideFoot />
      </div>
    </Dialog>
  );
}
