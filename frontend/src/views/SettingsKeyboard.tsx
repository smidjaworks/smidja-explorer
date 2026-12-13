// Settings › Keyboard (board 216): the groups of keys in a sticky list at
// the left, Everywhere then In a tool, each with its count of rows; the
// group chosen as KeyHints' table at the right. A search looks across every
// group: the list then holds the groups with a match, and a press on one
// scrolls to its rows. The keys come from the registry (keyhelp.ts), as the
// ? overlay's do. The only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { formatNumber, t } from "../i18n";
import * as help from "../keyhelp";
import { EmptyState, Heading, SidebarRow } from "../ui";
import { takeFocus } from "../ui/focus";
import { KeySearch, KeyTable, texts, titleOf } from "./KeysHelp";
import { SectionGuide } from "./LearnMore";

/** The element that holds a group's rows while searching, so a press in the list scrolls to it. */
const groupElementId = (id: help.Found["id"]): string => `keys-group-${id}`;

/** A group's lead: when its keys work. */
const leadOf = (id: help.Found["id"]): string => (help.isToolGroup(id) ? t("help.lead.tool") : t(`help.lead.${id}`));

/** Every key the app answers to: the heading with the field, then the chosen group, or what a search found. */
export function KeyboardSection(): JSX.Element {
  const [search, setSearch] = useState("");
  const searching = search.trim() !== "";
  return (
    <section class="settings__section">
      <div class="settings__head">
        <Heading level={1} title={t("settings.section.keyboard")}>
          {t("settings.keyboard.hint")}
        </Heading>
        <KeySearch value={search} onChange={setSearch} />
      </div>
      <SectionGuide section="keyboard" />
      {searching ? <Found search={search} onClear={() => setSearch("")} /> : <Chosen />}
    </section>
  );
}

export interface GroupListProps {
  groups: readonly help.Found[];
  current: help.Found["id"] | null;
  onChoose: (id: help.Found["id"]) => void;
}

/** A row of the list per group, with its count of rows; the chosen one marked. */
function GroupRows({ groups, current, onChoose }: GroupListProps): JSX.Element {
  return (
    <>
      {groups.map((g) => (
        <SidebarRow
          key={g.id}
          label={titleOf(g.id)}
          count={formatNumber(g.rows.length)}
          current={g.id === current}
          onClick={() => onChoose(g.id)}
        />
      ))}
    </>
  );
}

/** Up and Down choose the group above or below, as in every list of places; the focus goes with it. */
function stepKey(event: KeyboardEvent): void {
  const step = event.key === "ArrowDown" ? 1 : event.key === "ArrowUp" ? -1 : 0;
  if (step === 0 || event.altKey || event.ctrlKey) return;
  event.preventDefault();
  const next = help.stepGroup(help.chosen.value, step);
  help.chosen.value = next;
  const list = event.currentTarget;
  const at = help.allGroups.findIndex((g) => g.id === next);
  if (list instanceof HTMLElement) takeFocus(list.querySelectorAll<HTMLElement>(".ap-row")[at]);
}

/** The list of every group, Everywhere then In a tool, and the chosen group's keys beside it. */
function Chosen(): JSX.Element {
  const id = help.chosen.value;
  const group = help.allGroups.find((g) => g.id === id) ?? help.allGroups[0];
  const choose = (next: help.Found["id"]): void => {
    help.chosen.value = next;
  };
  const tools = help.allGroups.filter((g) => help.isToolGroup(g.id));
  const fixed = help.allGroups.filter((g) => !help.isToolGroup(g.id));
  return (
    <div class="keyboard">
      <nav class="keyboard__groups" aria-label={t("help.groups")} onKeyDown={stepKey}>
        <Heading level={4} title={t("help.everywhere")} />
        <GroupRows groups={fixed} current={id} onChoose={choose} />
        <Heading level={4} title={t("help.inTool")} />
        <GroupRows groups={tools} current={id} onChoose={choose} />
      </nav>
      {group ? <GroupKeys group={group} level={2} /> : null}
    </div>
  );
}

export interface GroupKeysProps {
  group: help.Found;
  /** 2: the one group chosen, with when its keys work and the note. 3: one of the groups a search found. */
  level: 2 | 3;
}

/** A group's heading with its count, and its keys as a table. */
function GroupKeys({ group, level }: GroupKeysProps): JSX.Element {
  const title = titleOf(group.id);
  return (
    <div class="keyboard__keys" id={level === 3 ? groupElementId(group.id) : undefined}>
      <Heading level={level} title={title} count={formatNumber(group.rows.length)}>
        {level === 2 ? leadOf(group.id) : undefined}
      </Heading>
      <KeyTable group={group} />
      {level === 2 ? <p class="hint">{t("help.note")}</p> : null}
    </div>
  );
}

export interface FoundProps {
  search: string;
  onClear: () => void;
}

/** What a search found: the groups with a match in the list, their rows beside it; or that nothing matches. */
function Found({ search, onClear }: FoundProps): JSX.Element {
  const found = help.matching(search, texts);
  if (found.length === 0) {
    return (
      <EmptyState plain icon="search" title={t("help.none")} action={t("help.clearFind")} onAction={onClear}>
        {t("help.none.hint")}
      </EmptyState>
    );
  }
  const count = found.reduce((n, g) => n + g.rows.length, 0);
  const scroll = (id: help.Found["id"]): void =>
    document.getElementById(groupElementId(id))?.scrollIntoView({ block: "start" });
  return (
    <div class="keyboard">
      <nav class="keyboard__groups" aria-label={t("help.groups")}>
        <Heading
          level={4}
          title={t("help.found", { count: found.length, matches: t("help.found.matches", { count }) })}
        />
        <GroupRows groups={found} current={null} onChoose={scroll} />
        <span class="hint keyboard__note">{t("help.found.hint")}</span>
      </nav>
      <div class="keyboard__found">
        {found.map((g) => (
          <GroupKeys key={g.id} group={g} level={3} />
        ))}
      </div>
    </div>
  );
}
