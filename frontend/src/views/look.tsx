// What the viewer's turn and flips do, in words, and a tile drawn turned:
// shared by the stage, the panel, the strip and the grid (board 35).

import type { ComponentChildren, JSX } from "preact";
import { t } from "../i18n";
import * as meta from "../metadata";
import type { Change, Turn } from "../transform";

/** "Turned 90° right · Flipped left to right". */
export const changesText = (changes: readonly Change[]): string =>
  meta.joined(changes.map((c) => t(`viewer.change.${c}`)));

/** The mark on a turned tile, "90°", as GridTile's badge; none for a file that is not turned. */
export const turnBadge = (turn: Turn): { badge?: string } =>
  turn === 0 ? {} : { badge: t("tile.turned", { degrees: turn * 90 }) };

export interface TurnedProps {
  turn: Turn;
  children: ComponentChildren;
}

/** A tile whose thumbnail the stylesheet draws turned; the thumbnail itself is not made again. */
export function Turned({ turn, children }: TurnedProps): JSX.Element {
  if (turn === 0) return <>{children}</>;
  return (
    <div class={turn % 2 === 1 ? "tile-turn tile-turn--side" : "tile-turn"} style={`--tile-turn: ${turn * 90}deg`}>
      {children}
    </div>
  );
}
