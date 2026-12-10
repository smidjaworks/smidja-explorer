// "Search with this description" lives apart from describing.ts: it opens a browser tab, and the
// tabs reach the viewer, which imports describing.ts, so a static import there would be a cycle.

import * as api from "./api";
import { folderPath } from "./folderpath";
import * as problem from "./problem";
import { sentenceTerm } from "./searchterms";
import { openSearchIn } from "./tabs";

/** "Search with this description" (board 83): a new browser tab in the picture's folder, the whole library searched by its text as a sentence, best match first (board 86). */
export async function searchWith(file: number, text: string): Promise<void> {
  let path = "";
  if (!(await problem.attempt(async () => (path = (await api.detail(file)).path)))) return;
  const dir = folderPath(path);
  if (dir === "") return;
  await openSearchIn(dir, (f) => ({ ...f, text: "", terms: [sentenceTerm(text)], scope: "library", bestMatch: true }));
}
