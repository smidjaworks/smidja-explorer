// Every key the registry of commands binds is written by a name of the
// catalogue in both languages, as Windows' key caps print it.

import { describe, expect, it } from "vitest";
import { idsOf, keysOf, scopes } from "../commands";
import { cs } from "./cs";
import { en } from "./en";
import { keyPartsIn } from "./format";

/** Every binding of every command. */
const bindings = (): string[] => scopes().flatMap((scope) => idsOf(scope).flatMap((id) => [...keysOf(scope, id)]));

/** The codes a catalogue has no name for, of the keys bound. */
function unnamed(catalogue: Readonly<Record<string, unknown>>): string[] {
  const missed = new Set<string>();
  for (const binding of bindings()) {
    keyPartsIn(binding, (code) => {
      const name = catalogue[`key.name.${code}`];
      if (typeof name === "string") return name;
      missed.add(code);
      return undefined;
    });
  }
  return [...missed].sort();
}

/** A letter or a sign is written as itself, the same in every language. */
const asItself = (code: string): boolean => /^[a-z+\-=?]$/.test(code);

describe("the names of the keys", () => {
  it("name every key bound that is not a letter or a sign, in both languages", () => {
    expect(unnamed(en).filter((code) => !asItself(code))).toEqual([]);
    expect(unnamed(cs).filter((code) => !asItself(code))).toEqual([]);
  });

  it("write the keys printed on the caps the same in both languages", () => {
    const czech: Readonly<Record<string, unknown>> = cs;
    const english: Readonly<Record<string, unknown>> = en;
    for (const code of ["delete", "backspace", "home", "end", "f2", "f6", "tab", "1", "comma"]) {
      expect(czech[`key.name.${code}`]).toBe(english[`key.name.${code}`]);
    }
    expect(english["key.name.delete"]).toBe("Delete");
  });
});
