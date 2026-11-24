// The question before a delete (design board 8): how many files, which ones,
// and where they go. Cancel comes first, so it is where the keyboard lands.

import type { JSX } from "preact";
import * as del from "../deleting";
import { formatList, t } from "../i18n";
import { Dialog } from "../ui";
import * as v from "../viewer";

/** The names of the first files, and how many more there are. */
function named({ ids, names }: del.Asking): string {
  const more = ids.length - names.length;
  const list = formatList(names);
  return more > 0 && names.length > 0 ? t("delete.more", { names: list, count: more }) : list;
}

/** Yes: the files go, and the viewer moves on from the one it showed. */
async function confirmed(): Promise<void> {
  await del.confirm();
  v.refill();
}

/** The question on screen, or nothing. */
export function DeleteDialog(): JSX.Element | null {
  const asked = del.asking.value;
  if (!asked) return null;
  const count = asked.ids.length;
  return (
    <Dialog
      title={t("delete.title", { count })}
      cancel={t("delete.cancel")}
      confirm={t("delete.confirm", { count })}
      onCancel={del.cancel}
      onClose={del.cancel}
      onConfirm={() => void confirmed()}
    >
      <p class="delete__names">{named(asked)}</p>
      <p>{t("delete.body")}</p>
    </Dialog>
  );
}
