// One card of Discover (boards 207, 225): an ExtensionCard of a listing, its
// button opening the review (Install, Update) or the installed one's page
// (Open), its name the extension's page in the marketplace; below the
// least level to install, or while another publisher's extension has its
// ID, the button is off with the reason (board 211).

import type { JSX } from "preact";
import type { MarketItem } from "../api";
import * as m from "../market";
import { install, isInstalling, otherInstalling } from "../marketinstall";
import { cardState, idOf, listingState, type CardState, type Listing } from "../marketstate";
import { t } from "../i18n";
import { ExtensionCard, isIconName, type ActionState, type ListingState } from "../ui";
import { pictureOf } from "./ExtensionParts";
import { aboutOf, asksOf, levelText, listedBy, listingAction, listingLabel, titleOf } from "./marketText";

export interface ListingCardProps {
  l: Listing;
  /** More than one source is read: the card names where it is listed. */
  named: boolean;
  /** A card in Discover's grid, or a row while it is narrow (board 227). */
  layout?: "card" | "row";
  /** lg in Discover's gallery and under Installed, with what it asks for (board 225). Default md. */
  size?: "md" | "lg";
}

/** Its button: off with why while its ID is taken, below the least level, when it needs a newer app, or while another is downloaded (Open is never). */
function actionState(i: MarketItem, shown: CardState): ActionState {
  if (shown === "taken") return { disabled: true, reason: t("market.item.taken.detail", { name: i.takenBy }) };
  if (shown === "below") return { disabled: true, reason: t("market.card.belowLevel") };
  if (shown === "needs") return { disabled: true, reason: t("market.item.needsApp.detail") };
  if (listingState(i) !== "installed" && otherInstalling(i.source, i.name))
    return { disabled: true, reason: t("market.oneAtATime") };
  return { busy: isInstalling(i.source, i.name) };
}

/** How ExtensionCard draws a state: an ID taken as the other two that cannot be installed. */
const lookOf = (shown: CardState): ListingState => (shown === "taken" ? "below" : shown);

/** A listing's card: the version it would install, how it stands here, one button. */
export function ListingCard({ l, named, layout = "card", size = "md" }: ListingCardProps): JSX.Element {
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
      {...pictureOf(i)}
      level={level.level}
      levelLabel={level.label}
      levelDetail={level.detail}
      levelTitle={level.title}
      state={lookOf(shown)}
      stateLabel={listingLabel(i)}
      action={listingAction(i)}
      actionState={actionState(i, shown)}
      onAction={act}
      onOpen={() => void m.openItem(i.source, i.name)}
      muted={shown === "needs" || lookOf(shown) === "below"}
      layout={layout}
      size={size}
      asks={size === "lg" ? asksOf(i) : []}
    />
  );
}
