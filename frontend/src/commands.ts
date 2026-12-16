// The one registry of commands: what the keyboard, the menus, the toolbar
// and the key help name. A command has an id, a scope, a label, its keys
// (the tables in ./commands), and what it does and whether it is offered
// (the handlers a feature module registers for its scope with `handle`).
// The registry imports no screen: a scope's module registers itself, and
// the tables are plain data, so keymap.ts and the key help read them
// without loading the app.

import type { Collection, DirNode, JobFailure, SavedView, WorkDone } from "./api";
import { browser, searchField, tabs } from "./commands/browser";
import type { Definition, Rules, Table } from "./commands/define";
import * as filemenus from "./commands/filemenus";
import { folder, picture, tab, tree, treeRow } from "./commands/menus";
import * as sidemenus from "./commands/sidemenus";
import * as tools from "./commands/tools";
import type { FileMenuTarget } from "./lookalikes";
import type { PictureTarget } from "./picturemenu";
import type { PinTarget } from "./pinmenu";
import type { Section } from "./sidebarorder";
import type { BatchTarget } from "./sources";
import type { ChipTarget } from "./suggestions";
import type { TagTarget } from "./tagging";
import type { TreeRow } from "./tree";
import { viewer } from "./commands/viewer";

export type { Definition, Match, PlainKey, Rules } from "./commands/define";

/** Every command, by its scope: where its keys work, or the menu it is a line of. */
export const tables = {
  browser,
  searchField,
  tabs,
  ...sidemenus, // the pin's first, then the sidebar's other things and the small menus
  viewer,
  ...tools,
  tree,
  treeRow,
  folder,
  picture,
  tab,
  ...filemenus,
} as const;

export type Scope = keyof typeof tables;

/** The ids of a scope's commands. */
export type CommandId<S extends Scope> = keyof (typeof tables)[S] & string;

/** How a scope reads a press (./commands/define), for those that do not read it exactly. */
const read: Readonly<Partial<Record<Scope, Rules>>> = {
  viewer: { match: "viewer" },
  compare: { match: "viewer" },
  review: { match: "exact", noWindows: ["similar", "find"] },
  tagMatch: { match: "exact", noWindows: "all" },
  fileLog: { match: "loose" },
  batches: { match: "loose" },
  history: { match: "loose" },
  tagManager: { match: "exact", noWindows: "all" },
  dupes: { match: "exact", noWindows: "all" },
  sequences: { match: "exact", noWindows: "all" },
  faces: { match: "exact", noWindows: "all" },
  picture: { match: "exact", noWindows: "all" },
  lookalikes: { match: "exact", noWindows: ["similar", "why", "tags", "favourite", "nsfw"] },
};

/** How a scope reads a press: exactly, the Windows key no matter, unless it says otherwise. */
export const rulesOf = (scope: Scope): Rules => read[scope] ?? { match: "exact" };

/** What the commands of a scope act on, for the scopes whose commands are of one thing: the folder a menu is on. The others act on what the screen has picked. */
export interface Targets {
  tree: DirNode;
  treeRow: TreeRow<DirNode>;
  folder: DirNode;
  picture: PictureTarget;
  /** The id of a tab of the strip. */
  tab: number;
  tag: TagTarget;
  sidebarSection: Section;
  batch: BatchTarget;
  lookalikeFile: FileMenuTarget;
  suggestion: ChipTarget;
  pin: PinTarget;
  collection: Collection;
  savedView: SavedView;
  queueFailed: readonly JobFailure[];
  queueDone: readonly WorkDone[];
  swatch: SwatchTarget;
  /** The file of a step of the sequence shown. */
  sequenceStep: number;
}

/** A colour of a picture's palette: the file it is of, and its code. */
export interface SwatchTarget {
  file: number;
  hex: string;
}

/** What `run`, `enabled` and `labelOf` take after the id: the scope's target, or nothing. */
export type On<S extends Scope> = S extends keyof Targets ? [on: Targets[S]] : [];

/** What a command does, and what the registry asks of it besides. */
export interface Handler<S extends Scope> {
  run: (...on: On<S>) => void;
  /** Whether a menu or a button offers it now; a key asks anyway, and the command does nothing where it cannot. Left out: always. */
  enabled?: (...on: On<S>) => boolean;
  /** Its label where that follows what it is on ("Unpin" on a pinned folder); left out: the table's. */
  label?: (...on: On<S>) => string;
}

/** The handlers of a scope: every command has one, a function where it only runs. */
export type Handlers<S extends Scope> = { readonly [I in CommandId<S>]: Handler<S> | ((...on: On<S>) => void) };

/** Every scope's handlers. */
type Store = { [S in Scope]: Handlers<S> };

const registered: Partial<Store> = {};

/** A scope's module registers what its commands do. The last to register a scope holds it. */
export function handle<S extends Scope>(scope: S, handlers: Store[S]): void {
  registered[scope] = handlers;
}

/** Whether a scope's handlers are registered: its module is loaded. */
export const handled = (scope: Scope): boolean => registered[scope] !== undefined;

/** A scope's handlers; undefined while its module is not loaded. */
const handlersOf = <S extends Scope>(scope: S): Store[S] | undefined => registered[scope];

/** A command's handler; undefined while its scope's module is not loaded. */
function handlerOf<S extends Scope>(scope: S, id: CommandId<S>): Handler<S> | undefined {
  const found = handlersOf(scope)?.[id];
  return typeof found === "function" ? { run: found } : found;
}

/** Runs a command. */
export function run<S extends Scope>(scope: S, id: CommandId<S>, ...on: On<S>): void {
  handlerOf(scope, id)?.run(...on);
}

/** Whether a command is offered now: a menu greys it, a button mutes it, while it is not. */
export function enabled<S extends Scope>(scope: S, id: CommandId<S>, ...on: On<S>): boolean {
  return handlerOf(scope, id)?.enabled?.(...on) ?? true;
}

/** The label a command gives itself for what it is on, or undefined: then the table's label is drawn (labelKey). */
export function ownLabel<S extends Scope>(scope: S, id: CommandId<S>, ...on: On<S>): string | undefined {
  return handlerOf(scope, id)?.label?.(...on);
}

// ---- the tables, read ----

const plain: Readonly<Record<Scope, Table>> = tables;

/** Whether a name is a command of the scope. */
export const isCommand = <S extends Scope>(scope: S, id: string): id is CommandId<S> => Object.hasOwn(plain[scope], id);

/** The scopes, in the order of the tables. */
export const scopes = (): Scope[] => Object.keys(tables).filter((s): s is Scope => Object.hasOwn(tables, s));

/** The ids of a scope's commands, in the order of its table. */
export const idsOf = <S extends Scope>(scope: S): CommandId<S>[] =>
  Object.keys(plain[scope]).filter((id): id is CommandId<S> => isCommand(scope, id));

/** A command as its table writes it. */
export function definition<S extends Scope>(scope: S, id: CommandId<S>): Definition {
  const found = plain[scope][id];
  if (found === undefined) throw new Error(`no command ${scope}/${id}`);
  return found;
}

/** The keys that ask for a command in its scope; none for a command of the menus alone. */
export const keysOf = <S extends Scope>(scope: S, id: CommandId<S>): readonly string[] =>
  definition(scope, id).keys ?? [];

/** The key written beside a command: its hint, else its first key; undefined for a command without one. */
export function hintKey<S extends Scope>(scope: S, id: CommandId<S>): string | undefined {
  const { hint, keys } = definition(scope, id);
  return hint ?? keys?.[0];
}
