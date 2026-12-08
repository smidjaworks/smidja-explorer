// The parts of a path, apart from the screens, so a module the tabs reach
// (the descriptions) can use them without importing the tabs.

/** The last part of a path, separators at its end left out: a file's or a folder's name; the path itself when it has no part. */
export function lastPart(path: string): string {
  const parts = path.split(/[\\/]/).filter((p) => p !== "");
  return parts[parts.length - 1] ?? path;
}

/** The folder a file is in, by its path; "D:\" for a file at the top of a drive, "" for a path without a folder. */
export function folderPath(path: string): string {
  const cut = path.lastIndexOf("\\");
  if (cut < 0) return "";
  return cut === 2 ? path.slice(0, 3) : path.slice(0, cut);
}
