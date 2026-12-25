// The extensions' commands of the fake API (board 195): the commands
// listed are a test's to set, starting and cancelling a run are spies, and
// extensions.ran is sent by the test, as Go would when a run ends.

import { vi } from "vitest";
import type { ExtensionMenuCommand, ExtensionRan } from "../api";
import type { runExtensionCommand } from "../api/extensioncommands";

/** What runExtensionCommand is asked. */
type RunRequest = Parameters<typeof runExtensionCommand>[0];

/** The dead-link checker's command on files, with what a test changes. */
export const commandFixture = (over: Partial<ExtensionMenuCommand> = {}): ExtensionMenuCommand => ({
  extension: "dead-links",
  extensionName: { en: "Dead links", cs: "Mrtvé odkazy" },
  icon: "",
  id: "check",
  scope: "files",
  label: { en: "Check links", cs: "Zkontrolovat odkazy" },
  max: 100,
  asks: false,
  running: false,
  hook: "",
  ...over,
});

/** A run of that command that ended well and wrote nothing, with what a test changes. */
export const ranFixture = (over: Partial<ExtensionRan> = {}): ExtensionRan => ({
  run: "r1",
  extension: "dead-links",
  command: "check",
  state: "done",
  done: 1,
  calls: 1,
  files: 1,
  failed: 0,
  failure: "",
  code: "",
  message: "",
  toast: "",
  openSearch: "",
  openFile: 0,
  hasView: false,
  dialog: "",
  written: { added: 0, removed: 0, files: 0, made: [], claims: 0, step: 0 },
  refused: [],
  ...over,
});

export function fakeExtensionRuns() {
  let commands: ExtensionMenuCommand[] = [];
  const listeners = new Set<(ran: ExtensionRan) => void>();
  const spies = {
    extensionCommands: vi.fn(async (): Promise<ExtensionMenuCommand[]> => commands),
    runExtensionCommand: vi.fn(async (_req: RunRequest): Promise<string> => "r1"),
    cancelExtensionCommand: vi.fn(async (_extension: string, _command: string): Promise<void> => undefined),
    onExtensionRan: vi.fn((fn: (ran: ExtensionRan) => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
  };
  return {
    spies,
    controls: {
      /** The commands the owner may run now. */
      list: (...now: ExtensionMenuCommand[]): void => {
        commands = now;
      },
      /** Sends extensions.ran: a command's run ended. */
      ended: (ran: ExtensionRan): void => listeners.forEach((fn) => fn(ran)),
    },
    reset: (): void => {
      commands = [];
      listeners.clear();
    },
  };
}
