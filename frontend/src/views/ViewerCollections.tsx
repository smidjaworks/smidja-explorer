// The part "Collections" of the viewer's panel, under Tags (boards 41 and
// 88): a Disclosure like every part, folded at first and kept with the
// panel's folds, with "Add" at the end of its heading, which opens the list
// of collections; inside, a chip per collection the file is in, whose cross
// takes it out of that one.

import type { JSX } from "preact";
import type { Collection } from "../api";
import * as coll from "../collections";
import { t } from "../i18n";
import * as meta from "../metadata";
import { Chip, Disclosure } from "../ui";
import { PickerButton } from "./CollectionPicker";
import { nameOf } from "./Collections";

export interface ViewerCollectionsProps {
  id: number;
}

/** The collections the file is in, in the sidebar's order. */
function holding(id: number): Collection[] {
  const member = coll.membership.value;
  const ids = member?.file === id ? member.ids : [];
  return coll.list.value.filter((c) => ids.includes(c.id));
}

/** The collections of the file shown, each with its cross, and "Add". */
export function ViewerCollections({ id }: ViewerCollectionsProps): JSX.Element {
  const list = holding(id);
  return (
    <Disclosure
      title={t("viewer.collections")}
      open={meta.panel.value.collections}
      onToggle={(open) => meta.setOpen("collections", open)}
      summary={list.length > 0 ? t("viewer.collections.count", { count: list.length }) : t("viewer.collections.none")}
      end={
        <PickerButton label={t("viewer.collections.add")} files={() => [id]} size="xs" variant="plain" icon="plus" />
      }
    >
      {list.length > 0 ? (
        <div class="tag-list">
          {list.map((c) => (
            <Chip
              key={c.id}
              onRemove={() => void coll.removeFrom(c.id, [id])}
              removeLabel={t("viewer.collections.remove", { name: nameOf(c) })}
            >
              {nameOf(c)}
            </Chip>
          ))}
        </div>
      ) : (
        <span class="hint">{t("viewer.collections.none")}</span>
      )}
    </Disclosure>
  );
}
