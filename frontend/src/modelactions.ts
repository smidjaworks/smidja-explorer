// What a row's button does in Settings › Models (boards 9 and 87), and the few
// things the model screens open: a download asks first (its licences, or a
// folder when there is none to write to), and so does Accept on files got
// by hand; a waiting one leaves Go's queue, a ready one is asked to become
// active, a failed one is fetched again, a file in the way is shown.

import { joinPath } from "./folderpath";
import * as api from "./api";
import type { Model } from "./api";
import { SERVER_ROLE } from "./gpupack";
import * as ask from "./licenceask";
import type { RowAction } from "./modelrows";
import * as models from "./models";
import * as folder from "./modelsfolder";

/** Starts a download: asks for a folder first when the models folder can't be written, else asks for the licences. */
export function startDownload(id: string, pickTitle: string): void {
  if ((models.state.value?.folder.state ?? "") !== "") {
    void folder.choose(pickTitle);
    return;
  }
  ask.ask(id);
}

/** Does what a row's button says. `pickTitle` titles the folder dialog when one opens. */
export function run(action: RowAction, m: Model, role: string, pickTitle: string): void {
  switch (action) {
    case "download":
    case "accept":
      startDownload(m.id, pickTitle);
      return;
    case "showFiles":
      void models.showFiles(m.id);
      return;
    case "cancel":
      void models.cancelWaiting(m.id);
      return;
    case "activate":
      models.askSwitch(role, m.id);
      return;
    case "changeFolder":
      void folder.choose(pickTitle);
      return;
    default:
      void models.retry(m.id);
  }
}

/** Where an entry's files are kept: its folder under the models folder. */
export function folderOf(m: Model): string {
  const root = models.state.value?.folder.path ?? "";
  if (m.kind !== "runtime") return joinPath(root, "models", m.id);
  return joinPath(root, m.roles.includes(SERVER_ROLE) ? "llama-server" : "runtime");
}

/** Whether an address is one the model screens open: an https page (the catalogue holds no other). */
export const webPage = (url: string): boolean => /^https:\/\/[^\s/]+/i.test(url);

/** Opens a model card or a licence's page in the browser; https only. */
export const openPage = async (url: string): Promise<boolean> =>
  webPage(url) && (await api.failInto(models.refused, () => api.openURL(url)));
