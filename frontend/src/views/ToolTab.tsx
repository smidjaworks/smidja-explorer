// The frame of a tool's tab over the browser (the tag manager, the
// duplicates, the file log...): it takes the keyboard while it is open and
// gives it back after. What is inside, the problem line too, is the tab's.
// And the states every tool tab shows in place of its content (board 75):
// loading, empty, what it needs first, a load that failed.

import type { ReadonlySignal } from "@preact/signals";
import type { ComponentChildren, JSX } from "preact";
import type { ApiError } from "../api";
import { cardOff } from "../findsimilar";
import { featureLook } from "../gpupack";
import * as models from "../models";
import { errorText, t } from "../i18n";
import { openModels } from "../tabs";
import { LoadFailed, TabState, type TabStateProps } from "../ui";
import { useTakesKeys } from "./takesKeys";

export interface ToolTabProps {
  /** The tab's own class beside `tagman`, such as `dupes`; none for the tag manager. */
  name?: string;
  /** The window's keys while the tab is open. */
  onKey: (event: KeyboardEvent) => void;
  children: ComponentChildren;
}

/** An open tool tab: focused when it opens, hearing the window's keys while it is open. */
export function ToolTab({ name, onKey, children }: ToolTabProps): JSX.Element {
  const root = useTakesKeys(onKey);
  return (
    <div class={name === undefined ? "tagman" : `tagman ${name}`} ref={root} tabIndex={-1}>
      {children}
    </div>
  );
}

/** A tool tab's TabState where its content would be, in a panel under its heading and bar (board 75). */
export function ToolState(props: TabStateProps): JSX.Element {
  return (
    <div class="panel tool__state">
      <TabState {...props} />
    </div>
  );
}

/** Why the card is in the way, as Models says it: no NVIDIA card at all, or another reason Models gives. */
function cardText(): string {
  const features = models.state.value?.features;
  return features && featureLook(features) === "noCard" ? t("tabstate.noNvidia") : t("tabstate.noCard");
}

export interface NeedsModelProps {
  /** {What} needs the image similarity model. */
  title: string;
  /** {What} needs a supported NVIDIA graphics card: said instead while model features are off on this computer. */
  cardTitle: string;
  /** What to do about the model. */
  children: ComponentChildren;
  /** In a panel of its own (a tool tab's), or in the tab's panel as it is. Default true. */
  panel?: boolean;
}

/**
 * What a tab needs first (board 75): the image similarity model, with Open
 * Models; or, without a supported card, the card, with Open Models too,
 * where it says why and what still works (board 175).
 */
export function NeedsModel({ title, cardTitle, children, panel = true }: NeedsModelProps): JSX.Element {
  const state: TabStateProps = cardOff()
    ? { state: "needs", title: cardTitle, children: cardText(), action: t("tabstate.openModels"), onAction: openModels }
    : { state: "needs", title, children, action: t("tabstate.openModels"), onAction: openModels };
  return panel ? <ToolState {...state} /> : <TabState {...state} />;
}

export interface TabFailedProps {
  /** What could not be loaded, as a lead-in. */
  title: string;
  /** Why, as Go said; none when it did not say. */
  error: ApiError | null;
  /** Reads again; without it there is no Try again. */
  onRetry?: () => void;
}

/** A load that failed (board 75): LoadFailed, why in the error's words, Try again. */
export function TabFailed({ title, error, onRetry }: TabFailedProps): JSX.Element {
  return (
    <LoadFailed title={title} {...(onRetry ? { action: t("tabstate.tryAgain"), onAction: onRetry } : {})}>
      {error ? errorText(error) : null}
    </LoadFailed>
  );
}

/** A tool tab's load that failed, in a panel of its own over or in place of the content. */
export function ToolFailed(props: TabFailedProps): JSX.Element {
  return (
    <div class="panel notice">
      <TabFailed {...props} />
    </div>
  );
}

export interface ListFailedProps {
  /** What could not be loaded, as a lead-in. */
  title: string;
  /** Why the last read of the tab's list failed; null once one works. */
  failed: ReadonlySignal<ApiError | null>;
  /** Reads the list again. */
  onRetry: () => void;
}

/** A read of a tab's list that failed, with Try again (board 75): in place of the list while none was read, above it after; nothing while none failed. */
export function ListFailed({ title, failed, onRetry }: ListFailedProps): JSX.Element | null {
  const error = failed.value;
  return error ? <ToolFailed title={title} error={error} onRetry={onRetry} /> : null;
}
