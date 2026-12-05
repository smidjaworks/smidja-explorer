// What is kept up to date with Go while the app runs. A module that holds
// something Go changes registers itself here by its own name (`live`): how
// it starts listening to the events, and how it reads again what it holds
// after an event was missed (ADR 0019). app.tsx walks the list once Boot
// has answered (`listenAll`) and at each missed event (`readAllAgain`), so
// it names no module. liveparts.ts loads every one of them.
//
// The parts run in the order they registered, except where one names the
// parts it comes `after`: those listen to the same event and are told first.

/** What a module does to stay up to date. */
export interface Live {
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
