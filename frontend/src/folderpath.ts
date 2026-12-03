// The folder of a file's path, apart from the screens, so a module the
// tabs reach (the descriptions) can use it without importing the tabs.

/** The folder a file is in, by its path; "D:\" for a file at the top of a drive, "" for a path without a folder. */
export function folderPath(path: string): string {
  const cut = path.lastIndexOf("\\");
  if (cut < 0) return "";
  return cut === 2 ? path.slice(0, 3) : path.slice(0, cut);
}
