import { beforeEach, describe, expect, it } from "vitest";
import type { ExtensionMenuCommand } from "./api";
import { entries, extensionsSubmenu, fullName, isExtensionPick, pickedCommand } from "./extensioncommands";
import type { MenuEntry, MenuSubmenu } from "./ui";

const command = (over: Partial<ExtensionMenuCommand>): ExtensionMenuCommand => ({
  extension: "dead-links",
  extensionName: { en: "Dead link checker", cs: "Kontrola mrtvých odkazů" },
  icon: "link",
  id: "check-links-files",
  scope: "files",
  label: { en: "Check links" },
  max: 100,
  asks: false,
  running: false,
  hook: "",
  ...over,
});

/** The lines of the submenu, or none. */
function linesOf(
  menu: readonly MenuEntry<string>[],
): { label: string; hint?: string; disabled?: boolean; value: string }[] {
  const sub = menu.find((e): e is MenuSubmenu<string> => e !== "-" && "items" in e);
  if (sub === undefined) return [];
  return sub.items.flatMap((e) => (e === "-" || "items" in e ? [] : [e]));
}

describe("the extensions' commands in a menu", () => {
  beforeEach(() => {
    entries.value = [
      command({}),
      command({ id: "check-links", scope: "folder" }),
      command({
        extension: "translate",
        extensionName: { en: "Tag translator" },
        id: "tr",
        label: { en: "Translate tags…" },
        asks: true,
      }),
    ];
  });

  it("lists a scope's commands with the extension's name as the hint", () => {
    const lines = linesOf(extensionsSubmenu<string>("files", 12));
    expect(lines.map((l) => l.label)).toEqual(["Check links", "Translate tags…"]);
    expect(lines[0]).toMatchObject({ hint: "Dead link checker", value: "ext:dead-links/check-links-files" });
    expect(lines[0]?.disabled).toBeUndefined();
  });

  it("greys a line with its reason: past max, asking first, running", () => {
    expect(linesOf(extensionsSubmenu<string>("files", 120))[0]).toMatchObject({
      disabled: true,
      reason: "Takes at most 100 files",
    });
    expect(linesOf(extensionsSubmenu<string>("files", 1))[1]).toMatchObject({
      disabled: true,
      reason: "Needs a newer smidja explorer",
    });
    entries.value = [command({ running: true })];
    expect(linesOf(extensionsSubmenu<string>("files", 1))[0]).toMatchObject({
      disabled: true,
      reason: "Already running",
    });
  });

  it("has no submenu when no extension has a command of the scope", () => {
    expect(extensionsSubmenu<string>("app", 0)).toEqual([]);
    entries.value = [];
    expect(extensionsSubmenu<string>("folder", 0)).toEqual([]);
  });

  it("finds the command a line names and the name of its Queue line", () => {
    expect(isExtensionPick("ext:dead-links/check-links")).toBe(true);
    expect(isExtensionPick("open")).toBe(false);
    expect(pickedCommand("ext:dead-links/check-links")?.scope).toBe("folder");
    expect(fullName("dead-links/check-links")).toBe("Dead link checker: Check links");
    expect(fullName("gone/cmd")).toBe("gone/cmd");
  });
});
