// What is kept up to date with Go while the app runs. A module that holds
// something Go changes registers itself here by its own name (`live`): what
// it starts before Boot answers (`early`), what it takes from Boot
// (`booted`), how it starts listening to the events, how it reads again what
// it holds after an event was missed (ADR 0019), and what it does when Go
// says thumbnails were stored, tags, counts or sources changed (the topics,
// which liveevents.ts listens to once for all). app.tsx walks the list, so
// it names no module. liveparts.ts loads every one of them.
//
// The parts run in the order they registered, except where one names the
// parts it comes `after`: those listen to the same event and are told first.

import type { BootInfo, CountsChange, FileRow } from "./api";

/** The events of Go that several parts follow, each with what it carries. */
export interface Topics {
  /** thumbs.ready: thumbnails were stored for these files, or for any. */
  onThumbs: [files: number[], all: boolean];
  /** tags.changed: the tags of these files changed, or of any. */
  onTags: [files: number[], all: boolean];
  /** counts.changed (ADR 0051): which counts moved. */
  onCounts: [change: CountsChange];
  /** sources.changed: where files came from changed. */
  onSources: [];
  /** Files are hidden this moment (nsfw.ts): what is drawn of those the test names goes before anything is read again. `all` says it is every one marked, not the few just marked: what cannot say which of its files are goes whole. */
  onHiding: [gone: (row: Pick<FileRow, "id" | "nsfw">) => boolean, all: boolean];
  /** nsfw.changed: what is marked NSFW, or whether it is shown, changed (nsfwhiding.ts): what readAgain does not read is read again, and what is kept for a screen not shown goes. */
  onNsfw: [];
  /** The marks changed while such files are shown: the rows a screen holds of its own are read again, for their badges. */
  onMarked: [];
}

/** What a part does on each topic it follows. */
export type Heard = { [T in keyof Topics]?: (...args: Topics[T]) => void };

/** What a module does to stay up to date. */
export interface Live extends Heard {
  /** Starts what needs nothing from Boot, before Boot answers: one-off reads and effects. */
  early?: () => void;
  /** Boot answered: it takes what Boot carries, after every part has started listening. */
  booted?: (boot: BootInfo | null) => void;
  /** Starts it, once Boot has answered: it listens to Go's events and reads what they keep up to date. */
  listen?: () => void;
  /** An event was missed: it reads again what it holds or shows. */
  readAgain?: () => void;
  /** The parts that start, and read again, before it. */
  after?: readonly string[];
}

const parts = new Map<string, Live>();

/** A module registers how it stays up to date, under its own name. The last to register a name holds it. */
export function live(name: string, part: Live): void {
  parts.set(name, part);
}

/** The names registered, in the order they run: as registered, each after the parts it names. */
export function names(): string[] {
  const out: string[] = [];
  const seen = new Set<string>();
  const place = (name: string): void => {
    if (seen.has(name)) return;
    seen.add(name); // before its own `after`, so two parts that name each other still end
    for (const before of parts.get(name)?.after ?? []) if (parts.has(before)) place(before);
    out.push(name);
  };
  for (const name of parts.keys()) place(name);
  return out;
}

/** The part registered under a name. */
export const partOf = (name: string): Live | undefined => parts.get(name);

/** Starts every part, in order. */
export function listenAll(): void {
  for (const name of names()) parts.get(name)?.listen?.();
}

/** An event was missed: every part reads again what it holds, in order. */
export function readAllAgain(): void {
  for (const name of names()) parts.get(name)?.readAgain?.();
}

/** Starts what every part needs before Boot answers, in order. */
export function startEarly(): void {
  for (const name of names()) parts.get(name)?.early?.();
}

/** Hands what Boot carries to every part that takes it, in order. */
export function bootAll(boot: BootInfo | null): void {
  for (const name of names()) parts.get(name)?.booted?.(boot);
}

/** Tells every part that follows a topic, in order. */
export function tell<T extends keyof Topics>(topic: T, ...args: Topics[T]): void {
  for (const name of names()) {
    const part: Heard | undefined = parts.get(name);
    const heard = part?.[topic];
    heard?.(...args);
  }
}
