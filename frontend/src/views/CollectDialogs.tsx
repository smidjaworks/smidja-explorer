// The two questions of boards 40 and 41: "New collection", with the files it
// adds, and "Save this search as a view", with what the view keeps. A name
// another has is refused under the field; Enter in it confirms.

import type { JSX } from "preact";
import type { SavedQuery } from "../api";
import * as coll from "../collections";
import * as flt from "../filter";
import { t } from "../i18n";
import * as ord from "../order";
import * as views from "../savedviews";
import { folderName } from "../searchfield";
import { Dialog, Field, PropertyList, type PropertyItem } from "../ui";
import { keepComposing } from "../ui/keys";
import { describe } from "./SortOrder";

export interface NamedFieldProps {
  label: string;
  value: string;
  refused: string;
  onChange: (name: string) => void;
  onEnter: () => void;
}

/** The name field of a question: Enter confirms. */
export function NamedField({ label, value, refused, onChange, onEnter }: NamedFieldProps): JSX.Element {
  const onKey = (event: KeyboardEvent): void => {
    if (keepComposing(event) || event.key !== "Enter") return;
    event.preventDefault();
    onEnter();
  };
  return (
    <div onKeyDown={onKey}>
      <Field
        label={label}
        value={value}
        spellcheck={false}
        onChange={onChange}
        {...(refused ? { error: refused } : {})}
      />
    </div>
  );
}

/** "New collection": "Make it and add 38 files", or "Make it" from the sidebar. */
export function NewCollectionDialog(): JSX.Element | null {
  const asked = coll.making.value;
  if (!asked) return null;
  const count = asked.files.length;
  return (
    <Dialog
      title={t("newCollection.title")}
      cancel={t("newCollection.cancel")}
      confirm={count > 0 ? t("newCollection.makeWith", { count }) : t("newCollection.make")}
      onCancel={coll.cancelNew}
      onConfirm={() => void coll.make()}
    >
      <NamedField
        label={t("newCollection.name")}
        value={asked.name}
        refused={asked.refused}
        onChange={coll.typeName}
        onEnter={() => void coll.make()}
      />
    </Dialog>
  );
}

/** How the sort a view keeps reads: "Best match, then added, newest first". */
export function sortText(q: SavedQuery): string {
  const keys = ord.valid(q.order);
  const rest = describe(keys.length > 0 ? keys : ord.fallback);
  return q.order[0]?.key === "match" ? t("views.kept.bestMatch", { rest }) : rest;
}

/** Where a view looks, by its scope. */
function whereText(q: SavedQuery): string {
  if (q.scope === "library") return t("views.kept.library");
  const folder = folderName();
  return q.scope === "folder" ? t("views.kept.folder", { folder }) : t("views.kept.below", { folder });
}

/** What a view keeps, as the question shows it (board 40). */
export function keptItems(q: SavedQuery): PropertyItem[] {
  const kind = flt.kindFromKinds(q.kinds);
  return [
    { label: t("views.kept.search"), value: q.text.trim() === "" ? t("views.kept.nothing") : q.text, mono: true },
    { label: t("views.kept.where"), value: whereText(q) },
    { label: t("views.kept.kinds"), value: t(`filter.kind.${kind}`) },
    { label: t("views.kept.sort"), value: sortText(q) },
    {
      label: t("views.kept.view"),
      value: t("views.kept.mode", { mode: t(`view.${views.modeOf(q.view)}`), size: q.size }),
    },
  ];
}

/** "Save this search as a view": its name, and what it keeps under it. */
export function SaveViewDialog(): JSX.Element | null {
  const asked = views.saving.value;
  if (!asked) return null;
  return (
    <Dialog
      title={t("views.save.title")}
      cancel={t("views.save.cancel")}
      confirm={t("views.save.confirm")}
      onCancel={views.cancelSave}
      onConfirm={() => void views.save()}
    >
      <NamedField
        label={t("views.save.name")}
        value={asked.name}
        refused={asked.refused}
        onChange={views.typeName}
        onEnter={() => void views.save()}
      />
      <PropertyList items={keptItems(views.queryNow())} />
    </Dialog>
  );
}
