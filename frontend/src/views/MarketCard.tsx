// One card of Browse (board 207): an ExtensionCard of a listing, its
// button opening the review (Install, Update) or the installed one's page
// (Open), its name the extension's page in the marketplace; below the
// least level to install, the button is off with the reason (board 211).

import type { JSX } from "preact";
import * as m from "../market";
import { install, isInstalling } from "../marketinstall";
import { cardState, idOf, listingState, type Listing } from "../marketstate";
import { t } from "../i18n";
import { ExtensionCard, isIconName } from "../ui";
import { aboutOf, levelText, listedBy, listingAction, listingLabel, titleOf } from "./marketText";

export interface ListingCardProps {
  l: Listing;
  /** More than one source is read: the card names where it is listed. */
  named: boolean;
  /** A card in Browse's grid, or a row while it is narrow (board 207, 2). */
  layout?: "card" | "row";
}

/** A listing's card: the version it would install, how it stands here, one button. */
export function ListingCard({ l, named, layout = "card" }: ListingCardProps): JSX.Element {
  const i = l.item;
  const level = levelText(i.level, i);
  const state = listingState(i);
  const shown = cardState(i);
  const act = (): void => {
    if (state === "installed") m.openInstalled(idOf(i));
    else void install(i.source, i.name);
  };
  return (
    <ExtensionCard
      name={titleOf(i)}
      publisher={i.publisher.name}
      {...(named ? { source: listedBy(l) } : {})}
      summary={aboutOf(i)}
      {...(isIconName(i.icon) ? { icon: i.icon } : {})}
      level={level.level}
      levelLabel={level.label}
      levelDetail={level.detail}
      levelTitle={level.title}
      state={shown}
      stateLabel={listingLabel(i)}
      action={listingAction(i)}
      actionState={{
        busy: isInstalling(i.source, i.name),
        ...(shown === "below" ? { disabled: true, reason: t("market.card.belowLevel") } : {}),
        ...(shown === "needs" ? { disabled: true, reason: t("market.item.needsApp.detail") } : {}),
      }}
      onAction={act}
      onOpen={() => void m.openItem(i.source, i.name)}
      muted={shown === "needs" || shown === "below"}
      layout={layout}
    />
  );
}
