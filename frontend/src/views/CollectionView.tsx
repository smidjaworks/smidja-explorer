// A collection open in the tab (board 40): its heading in place of the
// path, with how many files and how many are missing, and the empty states
// of Favourites and of a collection with nothing in it yet.

import type { JSX } from "preact";
import * as coll from "../collections";
import { t } from "../i18n";
import * as sorting from "../sorting";
import { EmptyState, Heading } from "../ui";
import { nameOf } from "./Collections";
import { NsfwHidden } from "./NsfwHidden";

/** "64 files · 2 missing", or "64 files". */
export function countText(files: number, missing: number): string {
  return missing > 0
    ? t("collection.countMissing", { count: files, missing })
    : t("collection.count", { count: files });
}

/** The collection's name, "Collection · your order", how many files it holds, and how to reorder it. */
export function CollectionHeading(): JSX.Element | null {
  const shown = coll.shown();
  if (!shown) return null;
  const yours = sorting.yourOrder();
  return (
    <div class="collection__heading">
      <Heading
        title={nameOf(shown)}
        meta={t(yours ? "collection.meta.yours" : "collection.meta.sorted")}
        count={countText(shown.files, shown.missing)}
      >
        {yours ? t("collection.hint") : undefined}
      </Heading>
    </div>
  );
}

/** Nothing in the collection yet: "No favourites yet", or "Nothing in Coat project yet". */
export function CollectionEmpty(): JSX.Element | null {
  const shown = coll.shown();
  if (!shown) return null;
  const favourites = coll.isFavourites(shown);
  return (
    <div class="state">
      <EmptyState
        plain
        icon={favourites ? "heart" : "images"}
        title={favourites ? t("collection.empty.favourites") : t("collection.empty.title", { name: shown.name })}
      >
        <NsfwHidden />
        {favourites ? t("collection.empty.favourites.hint") : t("collection.empty.hint")}
      </EmptyState>
    </div>
  );
}
