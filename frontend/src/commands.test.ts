// The registry of commands: its tables are sound (no id twice, no key
// twice in a scope, every binding one a press can make, every label in
// both languages), and every scope has its handlers once the app is loaded.

import { describe, expect, it, vi } from "vitest";
import { definition, idsOf, keysOf, rulesOf, scopes, type Scope } from "./commands";
import { cs } from "./i18n/cs";
import { en } from "./i18n/en";

vi.mock("./api", async () => (await import("./test/fakeApi")).fakeApi());

/** Every command, as scope/id. */
const all = (): string[] => scopes().flatMap((scope) => idsOf(scope).map((id) => `${scope}/${id}`));

/** What a binding may name as held in a scope that reads a press exactly, as keymap.ts writes it. */
const HELD = ["", "ctrl+", "alt+", "alt+shift+", "ctrl+shift+", "shift+"];

/** Whether a press can make the binding in its scope: what it names as held is what the key map writes, and a letter is in lower case. */
function reachable(scope: Scope, binding: string): boolean {
  const held = rulesOf(scope).match === "exact" ? HELD : ["", "ctrl+", "shift+"];
  const key = held
    .filter((h) => binding.startsWith(h) && binding.length > h.length)
    .map((h) => binding.slice(h.length))
    .find((k) => !/^(ctrl|alt|shift)\+./.test(k));
  return key !== undefined && (key.length > 1 || key === key.toLowerCase());
}

describe("the tables", () => {
  it("name every command once", () => {
    const ids = all();
    expect(ids.length).toBeGreaterThan(100);
    expect(new Set(ids).size).toBe(ids.length);
  });

  it("bind no key twice in one scope", () => {
    for (const scope of scopes()) {
      const keys = idsOf(scope).flatMap((id) => keysOf(scope, id));
      expect(
        keys.filter((key, i) => keys.indexOf(key) !== i),
        scope,
      ).toEqual([]);
    }
  });

  it("write every binding as a press makes it", () => {
    for (const scope of scopes()) {
      for (const id of idsOf(scope)) {
        for (const key of keysOf(scope, id)) expect(reachable(scope, key), `${scope}/${id}: ${key}`).toBe(true);
      }
    }
  });

  it("label every command in both languages, with a text that takes no values", () => {
    for (const scope of scopes()) {
      for (const id of idsOf(scope)) {
        const label: string = definition(scope, id).label;
        for (const catalogue of [en, cs]) {
          const text: unknown = Object.entries(catalogue).find(([key]) => key === label)?.[1];
          expect(typeof text === "string" && !text.includes("{"), `${scope}/${id}: ${label}`).toBe(true);
        }
      }
    }
  });

  it("name as refusing the Windows key only commands there are", () => {
    for (const scope of scopes()) {
      const refused = rulesOf(scope).noWindows;
      const ids: readonly string[] = idsOf(scope);
      if (Array.isArray(refused))
        expect(
          refused.filter((id) => !ids.includes(id)),
          scope,
        ).toEqual([]);
    }
  });
});

describe("the handlers", () => {
  it("are registered for every scope once the app's screens are loaded", async () => {
    await import("./views/App");
    const { handled } = await import("./commands");
    expect(scopes().filter((scope) => !handled(scope))).toEqual([]);
  });

  it("run a command, say whether it is offered, and do nothing for a scope not loaded", async () => {
    vi.resetModules();
    const fresh = await import("./commands");
    expect(fresh.handled("tabs")).toBe(false);
    expect(fresh.enabled("tabs", "edit.undo")).toBe(true);
    fresh.run("tabs", "edit.undo"); // nothing registered: nothing happens
    const ran: string[] = [];
    fresh.handle("queue", {
      "section.previous": () => ran.push("previous"),
      "section.next": { run: () => ran.push("next"), enabled: () => false, label: () => "Next one" },
      "section.focus": () => ran.push("focus"),
    });
    fresh.run("queue", "section.previous");
    fresh.run("queue", "section.next");
    expect(ran).toEqual(["previous", "next"]);
    expect(fresh.enabled("queue", "section.previous")).toBe(true);
    expect(fresh.enabled("queue", "section.next")).toBe(false);
    expect(fresh.ownLabel("queue", "section.next")).toBe("Next one");
    expect(fresh.ownLabel("queue", "section.focus")).toBeUndefined();
  });
});
