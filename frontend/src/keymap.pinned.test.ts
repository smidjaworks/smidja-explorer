// Pins what every key does in every scope, as it was before the commands
// moved into one registry (commands.ts): each press of the keys below, with
// every combination of Ctrl, Alt, Shift and the Windows key, and the command
// it gives. The list is a file; a binding that changes shows as a difference.

import { describe, expect, it } from "vitest";
import * as km from "./keymap";
import type { KeyPress } from "./keymap";
import type { Scope } from "./commands";

/** The scopes of the list, by the names it was written with. */
const pinned = [
  "browser",
  "tabs",
  "queue",
  "viewer",
  "review",
  "tagMatch",
  "fileLog",
  "batches",
  "history",
  "tagManager",
  "dupes",
  "sequences",
  "lookalikes",
  "similar",
  "pin",
] as const satisfies readonly Scope[];

/** The lookups of each scope, by the scope's name; the pins by number are no scope's. */
const scopes: Readonly<Record<string, (press: KeyPress) => string | number | undefined>> = {
  ...Object.fromEntries(pinned.map((scope) => [scope, (press: KeyPress) => km.commandFor(scope, press)])),
  pinNumber: km.pinNumberFor,
};

const letters = "abcdefghijklmnopqrstuvwxyz".split("");
const named = [
  ..."0123456789+=-,.?/ ".split(""),
  "ArrowLeft",
  "ArrowRight",
  "ArrowUp",
  "ArrowDown",
  "Enter",
  "Escape",
  "Delete",
  "Backspace",
  "Tab",
  "Home",
  "End",
  "F1",
  "F2",
  "F5",
  "F6",
  "F11",
];

/** Every press of a key: the sixteen combinations of what is held; a letter comes in capitals with Shift. */
function presses(key: string, letter: boolean): KeyPress[] {
  const out: KeyPress[] = [];
  for (let held = 0; held < 16; held++) {
    const shiftKey = (held & 4) !== 0;
    out.push({
      key: letter && shiftKey ? key.toUpperCase() : key,
      ctrlKey: (held & 1) !== 0,
      altKey: (held & 2) !== 0,
      shiftKey,
      metaKey: (held & 8) !== 0,
    });
  }
  return out;
}

/** A press as the list writes it: win+ctrl+alt+shift+key, the space as "Space". */
function nameOf(press: KeyPress): string {
  const held = [
    press.metaKey ? "win" : "",
    press.ctrlKey ? "ctrl" : "",
    press.altKey ? "alt" : "",
    press.shiftKey ? "shift" : "",
  ];
  return [...held.filter((h) => h !== ""), press.key === " " ? "Space" : press.key].join("+");
}

/** The list: one line per press that gives a command in a scope. */
function listed(): string {
  const all = [...letters.flatMap((k) => presses(k, true)), ...named.flatMap((k) => presses(k, false))];
  const lines: string[] = [];
  for (const [scope, find] of Object.entries(scopes)) {
    for (const press of all) {
      const command = find(press);
      if (command !== undefined) lines.push(`${scope}\t${nameOf(press)}\t${command}`);
    }
  }
  return `${lines.join("\n")}\n`;
}

describe("the bindings of every scope", () => {
  it("are the same from the list of descriptions and from Reading for what both have (board 239)", () => {
    const press = (key: string, ctrlKey = false): KeyPress => ({ key, ctrlKey, altKey: false, shiftKey: false });
    for (const [key, ctrl, id] of [
      ["F2", false, "rename"],
      ["f", true, "find"],
      ["k", true, "find"],
    ] as const) {
      expect(km.commandFor("descriptions", press(key, ctrl))).toBe(id);
      expect(km.commandFor("descriptionsReading", press(key, ctrl))).toBe(id);
    }
    expect(km.commandFor("descriptions", press("Enter"))).toBe("read");
    expect(km.commandFor("descriptionsReading", press("Enter"))).toBe("open");
    expect(km.commandFor("descriptionsReading", press("Enter", true))).toBe("saveNext");
    expect(km.commandFor("descriptions", press("1", true))).toBe("lines");
    expect(km.commandFor("descriptions", press("2", true))).toBe("cards");
  });

  it("are those pinned before the registry", async () => {
    await expect(listed()).toMatchFileSnapshot("./test/pinned/bindings.txt");
  });
});
