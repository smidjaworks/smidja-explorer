// The Not in the library banner closed for a folder (board 168): Hide for
// this folder keeps the folder's path in the settings; Settings › Folders
// lists them with Show again. Adding the folder to the library is still in
// the folder's menu and the address bar.

import * as api from "./api";
import * as boot from "./boot";
import * as problem from "./problem";

/** The folders the banner is hidden for, by path; none until the settings have been read. */
export const hiddenFolders = (): readonly string[] => boot.info.value?.settings?.notInLibraryHidden ?? [];

/** Whether the banner is hidden for the folder at a path. */
export const isHidden = (path: string): boolean => hiddenFolders().includes(path);

/** Hides the banner for a folder at once, and keeps it. */
export const hide = (path: string): Promise<void> =>
  isHidden(path) ? Promise.resolve() : keep([...hiddenFolders(), path]);

/** Shows the banner for a folder again, at once, and keeps it. */
export const showAgain = (path: string): Promise<void> => keep(hiddenFolders().filter((p) => p !== path));

/** Shows the list at once and keeps it; a failure to keep it shows as the window's problem. */
async function keep(next: string[]): Promise<void> {
  const held = boot.info.value;
  if (!held) return;
  boot.info.value = { ...held, settings: { ...held.settings, notInLibraryHidden: next } };
  await problem.attempt(async () => {
    await api.saveNotInLibraryHidden(next);
  });
}
