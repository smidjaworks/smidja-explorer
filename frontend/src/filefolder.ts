// The folder a file is in, asked of Go by the file's ID, for what opens a
// tab on it or looks in it.

import * as api from "./api";
import { folderPath } from "./folderpath";
import * as problem from "./problem";

/** The folder a file is in, as a search's scope; none when it cannot be read, which leaves the whole library as the scope. */
export async function similarFolderOf(file: number): Promise<api.SimilarFolder> {
  try {
    return await api.similarFolder(file);
  } catch {
    return { dir: 0, name: "" };
  }
}

/** The path of the folder a file is in, "D:\" for a file at the top of a drive; "" when it cannot be read, which shows as the window's problem. */
export async function folderPathOf(file: number): Promise<string> {
  let path = "";
  await problem.attempt(async () => (path = (await api.detail(file)).path));
  return folderPath(path);
}
