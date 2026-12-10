// The tag field of an extension's form (board 198, rule 4): the app's own
// tag field, choosing among the library's tags, with the names chosen as
// chips; with create, the last line adds the name typed as a new one, made
// only when the action's reply writes it. Its hint and its error stand under
// it.

import type { JSX } from "preact";
import type { Tag } from "../api";
import { t } from "../i18n";
import * as tagging from "../tagging";
import { InlineError } from "../ui";
import type { TagInputProps } from "../ui/blocks/host";
import { TagField } from "./TagField";

/** The ids of the library's tags among the names. */
function idsOf(names: readonly string[]): Set<number> {
  const wanted = new Set(names.map((n) => n.toLowerCase()));
  return new Set(tagging.vocabulary.value.filter((tag) => wanted.has(tag.name.toLowerCase())).map((tag) => tag.id));
}

/** An extension form's tag field, drawn by the app's tag field. */
export function ExtensionTagInput({ label, hint, error, create, names, onAdd, chips }: TagInputProps): JSX.Element {
  const add = (tag: Tag | string): void => (typeof tag === "string" ? onAdd(tag, false) : onAdd(tag.name, true));
  return (
    <div class="xb-stack">
      <TagField
        on={idsOf(names)}
        onAdd={add}
        label={label}
        labelShown
        allowNew={false}
        {...(create ? { newRow: (name: string) => ({ label: t("ext.form.newTag", { name }) }) } : {})}
      >
        {chips}
      </TagField>
      {error ? <InlineError>{error}</InlineError> : hint ? <span class="hint">{hint}</span> : null}
    </div>
  );
}
