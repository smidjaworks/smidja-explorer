// The large cards Installed shows of what the lists read in this run offer
// (board 224): More to discover under a short list, the first three not
// installed; To start with when none is installed. Nothing is asked of a
// source for them: they show what the lists read in this run hold (by
// Discover or Updates), taken when Installed opens or once they are read.
// The only markup written here is layout.

import type { JSX } from "preact";
import * as x from "../extensions";
import { compareText, t } from "../i18n";
import * as m from "../market";
import { idOf, listingsOf, shownListings, type Listing } from "../marketstate";
import { openExtensions } from "../tabs";
import { Heading } from "../ui";
import { ListingCard } from "./MarketCard";
import { aboutOf, titleOf } from "./marketText";

/** How many large cards each shows. */
const SHOWN = 3;

const words = (l: Listing): { title: string; about: string } => ({ title: titleOf(l.item), about: aboutOf(l.item) });

/** The first listings read that are not installed, by name; none before the lists were read. One installed since the lists were read counts as installed. */
function notInstalled(): Listing[] {
  const here = new Set((x.list.value?.extensions ?? []).map((e) => e.id));
  const all = listingsOf(m.items.value ?? []).filter((l) => l.item.installed === "" && !here.has(idOf(l.item)));
  const sorted = shownListings(all, { text: "", sort: "name", from: "", installable: false }, words, compareText);
  return sorted.slice(0, SHOWN);
}

export interface ListingCardsProps {
  shown: readonly Listing[];
}

/** The large cards in Discover's grid. */
function ListingCards({ shown }: ListingCardsProps): JSX.Element {
  return (
    <div class="market__grid market__grid--lg">
      {shown.map((l) => (
        <ListingCard key={`${l.item.source}/${l.item.name}`} l={l} named={false} size="lg" />
      ))}
    </div>
  );
}

/** More to discover, under Installed's list, with Open Discover; nothing while no list was read. */
export function ExtensionsMore(): JSX.Element | null {
  const shown = notInstalled();
  if (shown.length === 0) return null;
  return (
    <div class="settings__part">
      <Heading
        level={4}
        title={t("extab.more")}
        action={t("extab.openDiscover")}
        onAction={() => openExtensions("discover")}
      />
      <ListingCards shown={shown} />
    </div>
  );
}

/** Whether To start with has extensions to show. */
export const startersShown = (): boolean => notInstalled().length > 0;

/** To start with, under the empty state: the first three listed, with the source that lists them. */
export function ExtensionsStarters(): JSX.Element | null {
  const shown = notInstalled();
  const first = shown[0];
  if (first === undefined) return null;
  return (
    <div class="settings__part">
      <Heading
        level={4}
        title={t("extab.starters")}
        note={t("extab.starters.note", { source: first.item.sourceName })}
      />
      <ListingCards shown={shown} />
    </div>
  );
}
