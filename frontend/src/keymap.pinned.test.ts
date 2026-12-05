// Pins what every key does in every scope, as it was before the commands
// moved into one registry (commands.ts): each press of the keys below, with
// every combination of Ctrl, Alt, Shift and the Windows key, and the command
// it gives. The list is a file; a binding that changes shows as a difference.

import { describe, expect, it } from "vitest";
import * as km from "./keymap";
import type { KeyPress } from "./keymap";
import { pinKeyFor } from "./pins";

/** The lookups of each scope, by the scope's name. */
const scopes: Readonly<Record<string, (press: KeyPress) => string | number | undefined>> = {
  browser: km.commandFor,
  tabs: km.tabCommandFor,
  queue: km.queueCommandFor,
  viewer: km.viewerCommandFor,
  review: km.reviewCommandFor,
  tagMatch: km.tagMatchCommandFor,
  fileLog: km.fileLogCommandFor,
  batches: km.batchesCommandFor,
  history: km.historyCommandFor,
  tagManager: km.tagManagerCommandFor,
  dupes: km.dupesCommandFor,
  sequences: km.sequencesCommandFor,
  lookalikes: km.lookalikesCommandFor,
  similar: km.similarCommandFor,
  pin: pinKeyFor,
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
  it("are those pinned before the registry", async () => {
    await expect(listed()).toMatchFileSnapshot("./test/pinned/bindings.txt");
  });
});
