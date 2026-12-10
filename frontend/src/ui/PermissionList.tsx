import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { Button } from "./Button";
import { Checkbox } from "./Checkbox";
import { cx } from "./cx";
import { Field } from "./Field";
import { Icon } from "./Icon";

/** One permission an extension asks for: its name, the words that say what it gives or allows, and its state. */
export interface Permission {
  /** Its name, shown in mono: file.md5. */
  readonly id: string;
  readonly label: string;
  /** What it gives or allows, in mute under the label. */
  readonly line?: string;
  /** A write (what it may change in the library) carries the pencil. */
  readonly kind?: "give" | "write" | "place" | "event";
  /** Ticked; default true. */
  readonly granted?: boolean;
  /** Always given: ticked and disabled, a group's tick leaves it alone. */
  readonly always?: boolean;
  /** Added by an update, or asked beyond what was agreed: raised with a warn bar and the New pill. */
  readonly added?: boolean;
  /** Asked with a warning (paths, the files themselves, the place): the alert mark. */
  readonly warn?: boolean;
}

/** A group of permissions under its title: What it is given, What it may change, Where it shows. */
export interface PermissionGroup {
  readonly title: string;
  readonly items: readonly Permission[];
  /** A group's fold at first in a long list. */
  readonly open?: boolean;
}

/** The words of a long list, in the app's language. */
export interface PermissionWords {
  /** The mark of a permission added. */
  newLabel: string;
  /** A group's count at the right in a long list: 3 of 4 given. */
  givenLabel: (given: number, of: number) => string;
  /** The group tick's name, a whole sentence with the group's title: All of What it may change. */
  allLabel: (group: string) => string;
  /** The button under an open group's rows that need a decision: Show the other 3. */
  moreLabel: (n: number) => string;
  /** Said when nothing matches the find field. */
  noneLabel: string;
}

export interface PermissionListProps {
  groups: readonly PermissionGroup[];
  words: PermissionWords;
  /** One line over the list from the screen; give it whenever the list folds. */
  summary?: string;
  /** More rows than this and the groups fold. Default 12. */
  foldAt?: number;
  /** With it, a long list has a search Field over it, matching label, name and line. */
  findLabel?: string;
  /** A check or a cross in place of each Checkbox, for a list to read. */
  readOnly?: boolean;
  /** Called once per permission, also for each one a group tick changes. */
  onChange?: (id: string, granted: boolean) => void;
  "aria-label": string;
}

/** What every row and group is handed. */
export interface Shared {
  words: PermissionWords;
  readOnly: boolean;
  onChange: ((id: string, granted: boolean) => void) | undefined;
}

const given = (it: Permission): boolean => it.granted !== false;
const needsDecision = (it: Permission): boolean => it.kind === "write" || it.warn === true || it.added === true;
const matches = (it: Permission, q: string): boolean =>
  q === "" || [it.label, it.id, it.line ?? ""].some((s) => s.toLowerCase().includes(q));

export interface PermissionRowProps {
  item: Permission;
  shared: Shared;
}

export interface RowMarkProps {
  item: Permission;
}

/** The mark before a row's label: the pencil of a write, the alert of a warned one. */
function RowMark({ item }: RowMarkProps): JSX.Element | null {
  if (item.kind === "write") return <Icon name="pencil" size={12} class="ap-perms__write" />;
  if (item.warn) return <Icon name="alert" size={12} class="ap-perms__write" />;
  return null;
}

/** One permission: its tick (or check and cross), the label with its mark, the line, the name in mono. */
function PermissionRow({ item, shared }: PermissionRowProps): JSX.Element {
  return (
    <div class={cx("ap-perms__row", item.added && "is-added")}>
      {shared.readOnly ? (
        <Icon name={given(item) ? "check" : "close"} class="ap-perms__mark" />
      ) : (
        <Checkbox
          checked={given(item)}
          disabled={item.always === true}
          aria-label={item.label}
          onChange={(v) => shared.onChange?.(item.id, v)}
        />
      )}
      <div class="ap-perms__text">
        <span class="ap-perms__label">
          <RowMark item={item} />
          {item.label}
          {item.added ? <span class="ap-perms__new">{shared.words.newLabel}</span> : null}
        </span>
        {item.line ? <span class="ap-perms__line">{item.line}</span> : null}
      </div>
      <span class="ap-perms__id ap-mono">{item.id}</span>
    </div>
  );
}

export interface PermissionGroupViewProps {
  group: PermissionGroup;
  long: boolean;
  query: string;
  shared: Shared;
}

export interface GroupTickProps {
  group: PermissionGroup;
  shared: Shared;
}

/** The group's tick for all of its permissions that are not always given: ticked, mixed or not. */
function GroupTick({ group, shared }: GroupTickProps): JSX.Element {
  const free = group.items.filter((it) => it.always !== true);
  if (shared.readOnly || free.length === 0) return <span class="ap-perms__mark" />;
  const all = free.every(given);
  const none = free.every((it) => !given(it));
  return (
    <Checkbox
      checked={all ? true : none ? false : "mixed"}
      aria-label={shared.words.allLabel(group.title)}
      onChange={(v) => free.forEach((it) => shared.onChange?.(it.id, v))}
    />
  );
}

export interface OpenRowsProps {
  shown: readonly Permission[];
  query: string;
  shared: Shared;
}

/** An open group of a long list: the rows that need a decision and a button for the rest, or every row. */
function OpenRows({ shown, query, shared }: OpenRowsProps): JSX.Element {
  const [every, setEvery] = useState(false);
  const key = shown.filter(needsDecision);
  const some = query === "" && !every && key.length > 0 && key.length < shown.length;
  return (
    <div class="ap-perms__rows">
      {(some ? key : shown).map((it) => (
        <PermissionRow key={it.id} item={it} shared={shared} />
      ))}
      {some ? (
        <div class="ap-perms__more">
          <Button variant="plain" size="sm" onClick={() => setEvery(true)}>
            {shared.words.moreLabel(shown.length - key.length)}
          </Button>
        </div>
      ) : null}
    </div>
  );
}

export interface FoldGroupProps {
  group: PermissionGroup;
  query: string;
  shared: Shared;
}

/** A group of a long list: one folding row with its tick for all and its count; open, its rows. */
function FoldGroup({ group, query, shared }: FoldGroupProps): JSX.Element | null {
  const [opened, setOpened] = useState(group.open ?? group.items.some(needsDecision));
  const shown = group.items.filter((it) => matches(it, query));
  if (query !== "" && shown.length === 0) return null;
  const open = query !== "" || opened;
  return (
    <div class={cx("ap-perms__group", "ap-perms__group--fold", open && "is-open")}>
      <div class="ap-perms__head">
        <GroupTick group={group} shared={shared} />
        <button type="button" class="ap-perms__fold ap-ring" aria-expanded={open} onClick={() => setOpened(!open)}>
          <Icon name={open ? "chevron-down" : "chevron-right"} size={12} />
          <span class="ap-perms__title">{group.title}</span>
        </button>
        <span class="ap-perms__given">
          {shared.words.givenLabel(group.items.filter(given).length, group.items.length)}
        </span>
      </div>
      {open ? <OpenRows shown={shown} query={query} shared={shared} /> : null}
    </div>
  );
}

/** A group: whole in a short list, folding in a long one. */
function PermissionGroupView({ group, long, query, shared }: PermissionGroupViewProps): JSX.Element | null {
  if (long) return <FoldGroup group={group} query={query} shared={shared} />;
  return (
    <div class="ap-perms__group">
      {group.title ? <span class="ap-perms__title">{group.title}</span> : null}
      {group.items.map((it) => (
        <PermissionRow key={it.id} item={it} shared={shared} />
      ))}
    </div>
  );
}

/** What an extension asks for: each permission ticked or not, with what it gives; a long list folds into groups. */
export function PermissionList({
  groups,
  words,
  summary,
  foldAt = 12,
  findLabel,
  readOnly = false,
  onChange,
  "aria-label": ariaLabel,
}: PermissionListProps): JSX.Element {
  const [typed, setTyped] = useState("");
  const total = groups.reduce((n, g) => n + g.items.length, 0);
  const long = total > foldAt;
  const query = long && findLabel ? typed.trim().toLowerCase() : "";
  const found = groups.reduce((n, g) => n + g.items.filter((it) => matches(it, query)).length, 0);
  const shared: Shared = { words, readOnly, onChange };
  return (
    <div class={cx("ap-perms", long && "ap-perms--long")} role="group" aria-label={ariaLabel}>
      {summary ? <div class="ap-perms__summary">{summary}</div> : null}
      {long && findLabel ? (
        <Field search aria-label={findLabel} placeholder={findLabel} value={typed} onChange={setTyped} />
      ) : null}
      {query !== "" && found === 0 ? <span class="ap-perms__none">{words.noneLabel}</span> : null}
      {groups.map((g) => (
        <PermissionGroupView key={g.title} group={g} long={long} query={query} shared={shared} />
      ))}
    </div>
  );
}
