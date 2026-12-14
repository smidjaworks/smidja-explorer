// The one module that knows how the system writes and compares paths: its
// separator, its drives and shares, and whether two names that differ only
// in case are one name. Every other module takes a path apart, joins it or
// compares it here (ESLint holds it: no back slash, no drive letter
// elsewhere), so another system changes this file alone. Boot says the rule
// (`setPathRule`); until then, and in the tests, it is Windows': a back
// slash, a forward slash taken as one too, names without regard to case.
// It imports nothing, so a module the tabs reach (the descriptions) can use
// it without importing the tabs.

/** How the system writes and compares paths. */
export interface PathRule {
  /** The separator the system writes: "\\" on Windows, "/" elsewhere. */
  readonly sep: string;
  /** Whether two names that differ only in case are one name (Go's contracts.NamesFoldCase). */
  readonly foldCase: boolean;
}

const WINDOWS: PathRule = { sep: "\\", foldCase: true };
let rule: PathRule = WINDOWS;

/** Takes the system's rule, as Boot says it; an empty or missing separator keeps Windows'. */
export function setPathRule(sep: string | undefined, foldCase: boolean | undefined): void {
  rule = sep ? { sep, foldCase: foldCase ?? WINDOWS.foldCase } : WINDOWS;
}

/** The rule in force. */
export const pathRule = (): PathRule => rule;

/** Whether the paths are Windows': drives, shares, both slashes. */
const windows = (): boolean => rule.sep === "\\";

/** Whether a character separates the parts of a path; on Windows a forward slash does too. */
const isSep = (ch: string | undefined): boolean => ch === rule.sep || (windows() && ch === "/");

/** Where the last separator of a path is; -1 for none. */
function lastSep(path: string): number {
  for (let i = path.length - 1; i >= 0; i--) if (isSep(path[i])) return i;
  return -1;
}

/** A path without the separators at its end. */
function trimSeps(path: string): string {
  let end = path.length;
  while (end > 0 && isSep(path[end - 1])) end--;
  return path.slice(0, end);
}

/** The names a path is made of, the empty ones left out. */
export const pathParts = (path: string): string[] => path.split(windows() ? /[\\/]/ : /\//).filter((p) => p !== "");

/** The last part of a path, separators at its end left out: a file's or a folder's name ("D:" for the top of a drive); the path itself when it has no part. */
export function lastPart(path: string): string {
  const parts = pathParts(path);
  return parts[parts.length - 1] ?? path;
}

/** The last part of a path, or the whole path when it is a top (a drive's "D:\", "/") or has no separator: a folder's name for a tab or a pin. */
export function baseName(path: string): string {
  const trimmed = trimSeps(path);
  const cut = lastSep(trimmed);
  return cut < 0 ? path : trimmed.slice(cut + 1);
}

/** Whether a folder cut at `cut` is the top of its drive or of the system: "D:" before "\", "" before "/". */
const topAt = (cut: number): boolean => cut === (windows() ? 2 : 0);

/** The folder a file is in, by its path; "D:\" (or "/") for a file at the top, "" for a path without a folder. */
export function folderPath(path: string): string {
  const cut = lastSep(path);
  if (cut < 0) return "";
  return topAt(cut) ? path.slice(0, cut + 1) : path.slice(0, cut);
}

/** The top of a drive or of the system, as written once its separator is cut off: "D:" or "". */
const isBareTop = (up: string): boolean => (windows() ? up.endsWith(":") : up === "");

/** The folder above a path; the same path at the top of a drive (or at "/"). */
export function parentPath(path: string): string {
  const trimmed = trimSeps(path);
  const cut = lastSep(trimmed);
  if (cut < 0) return path;
  const up = trimmed.slice(0, cut);
  return isBareTop(up) ? up + rule.sep : up;
}

/** A path made of a folder and the names below it, one separator between each: "D:\" and "a" make "D:\a". */
export function joinPath(dir: string, ...names: readonly string[]): string {
  return names.reduce((at, name) => (isSep(at[at.length - 1]) ? at + name : at + rule.sep + name), dir);
}

/** The drive of a path as written ("E:"), "" for a path without one (and on a system without drives). */
export const driveOf = (path: string): string => (windows() ? (/^[A-Za-z]:/.exec(path)?.[0] ?? "") : "");

/** The volume a path is on, to compare two: its drive upper case ("D:"), or its share lower case ("\\server\share"); "" for neither. */
export function volumeOf(path: string): string {
  const drive = driveOf(path);
  if (drive !== "") return drive.toUpperCase();
  const share = windows() ? /^(\\\\[^\\]+\\[^\\]+)/.exec(path) : null;
  return share?.[1]?.toLowerCase() ?? "";
}

/** Whether a path is the top of a drive ("D:" or "D:\") or of the system ("/"). */
export const isTop = (path: string): boolean => (windows() ? /^[A-Za-z]:\\?$/.test(path) : path === "/");

/** What two spellings of one file or folder name share, by the system's case rule (Go's contracts.NameKey). */
export const nameKey = (name: string): string => (rule.foldCase ? name.toLowerCase() : name);

/** Whether two names are one name to the system: on Windows, case aside. */
export const sameName = (a: string, b: string): boolean => nameKey(a) === nameKey(b);

/** What two spellings of one path share, to key a map or compare: one separator, none at the end, case by the system's rule. */
export function pathKey(path: string): string {
  const one = windows() ? path.replace(/\//g, "\\") : path;
  return nameKey(trimSeps(one));
}

/** Whether two paths are one folder or file to the system. */
export const samePath = (a: string, b: string): boolean => pathKey(a) === pathKey(b);

/** Whether `inner` is `outer` or lies below it. */
export function within(inner: string, outer: string): boolean {
  const a = pathKey(inner);
  const b = pathKey(outer);
  return a === b || a.startsWith(b + rule.sep);
}

/** The part of `path` below `root`, as written ("WIP\2024"); undefined when it does not lie below it. */
export function below(path: string, root: string): string | undefined {
  const top = trimSeps(root);
  if (!pathKey(path).startsWith(pathKey(root) + rule.sep)) return undefined;
  return path.slice(top.length + 1);
}

/** Two paths in order, by the system's case rule. */
export const comparePaths = (a: string, b: string): number => nameKey(a).localeCompare(nameKey(b));
