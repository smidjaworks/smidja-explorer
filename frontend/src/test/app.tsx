// How a test over the fake API begins: fresh modules over a new fake disk.
// The test file mocks the API with fakeApi() first; these then load it.

import { fireEvent, render, screen, within } from "@testing-library/preact";
import { expect, vi } from "vitest";
import { controlsOf } from "./fakeApi";

type Api = typeof import("../api");

/** Fresh modules over a new fake disk: the API and the fake's controls. */
export async function freshApi() {
  vi.resetModules();
  const api = vi.mocked(await import("../api"));
  const fake = controlsOf(api);
  fake.reset();
  return { api, fake };
}

/**
 * Fresh modules with the state started and Pictures (folder 4) open: the
 * API, the fake's controls, state.ts as `s` and the state modules beside it
 * by name. What `before` does to the fake disk is there when the state first
 * reads it.
 */
export async function startedApp(before?: (api: Api) => Promise<unknown>) {
  const { api, fake } = await freshApi();
  if (before) await before(api);
  const s = await import("../state");
  s.start();
  await vi.waitFor(() => expect(s.location.value?.dir.id).toBe(4));
  return { api, fake, s, ...(await stateModules()) };
}

/** The modules that hold the browser's state beside state.ts, as the started app has them. */
async function stateModules() {
  const [boot, problem, rows, sorting, filtering, viewmode, shellcalls, tabstate] = await Promise.all([
    import("../boot"),
    import("../problem"),
    import("../rows"),
    import("../sorting"),
    import("../filtering"),
    import("../viewmode"),
    import("../shellcalls"),
    import("../tabstate"),
  ]);
  return { boot, problem, rows, sorting, filtering, viewmode, shellcalls, tabstate };
}

/** The started app with the settings drawn on `section`, as openSettingsAt opens them; `before` as for startedApp. */
export async function settingsAt(section?: string, before?: (api: Api) => Promise<unknown>) {
  const app = await startedApp(before);
  const set = await openSettingsAt(section);
  return { ...app, set };
}

/** Opens the Extensions tab at a view (board 223), as Tools and the sidebar open it, and draws it. */
export async function openExtensionsTab(view?: "discover" | "installed" | "updates") {
  await import("../extensionsview");
  const tabs = await import("../tabs");
  const { ExtensionsTab } = await import("../views/ExtensionsTab");
  tabs.openExtensions(view);
  render(<ExtensionsTab />);
  return tabs;
}

/** Shows a view of the open Extensions tab by a press on its column's row ("Discover", "Installed", "Updates"). */
export async function extensionsView(name: "Discover" | "Installed" | "Updates"): Promise<void> {
  const column = within(await screen.findByRole("navigation", { name: "Extensions" }));
  fireEvent.click(column.getByRole("button", { name: new RegExp(`^${name}`) }));
}

/**
 * Opens the settings over the started app and draws them, on the section
 * whose button in the list at the left is named `section`, or on the first. Returns the settings module.
 */
export async function openSettingsAt(section?: string) {
  const set = await import("../settings");
  const { Settings } = await import("../views/Settings");
  set.show();
  render(<Settings />);
  if (!section) return set;
  const sections = within(await screen.findByRole("navigation", { name: "Sections of the settings" }));
  fireEvent.click(sections.getByRole("button", { name: section }));
  return set;
}
