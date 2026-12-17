// The question before a delete (design board 8): how many files, which ones,
// and where they go. Cancel comes first, so it is where the keyboard lands.

import type { JSX } from "preact";
import * as del from "../deleting";
import { namesAndMore, t } from "../i18n";
import { Dialog } from "../ui";
import * as v from "../viewer";

/** The names of the first files, and how many more there are. */
const named = ({ ids, names }: del.Asking): string => namesAndMore(names, ids.length);

/** Yes: the files go, and the viewer moves on from the one it showed. */
async function confirmed(): Promise<void> {
  await del.confirm();
  v.refill();
}

/** The question on screen, or nothing. */
export function DeleteDialog(): JSX.Element | null {
  const asked = del.asking.value;
  if (!asked) return null;
  const { count } = asked;
  return (
    <Dialog
      title={t("delete.title", { count })}
      cancel={t("delete.cancel")}
      confirm={t("delete.confirm", { count })}
      onCancel={del.cancel}
      onConfirm={() => void confirmed()}
    >
      <p class="delete__names">{named(asked)}</p>
      {count > asked.ids.length ? <p>{t("delete.grouped", { count: count - asked.ids.length })}</p> : null}
      <p>{t("delete.body")}</p>
    </Dialog>
  );
}
