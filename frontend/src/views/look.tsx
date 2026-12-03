// What the viewer's turn and flips do, in words, and a tile drawn turned:
// shared by the stage, the panel, the strip and the grid (board 35).

import { t } from "../i18n";
import * as meta from "../metadata";
import type { Change, Turn } from "../transform";

/** "Turned 90° right · Flipped left to right". */
export const changesText = (changes: readonly Change[]): string =>
  meta.joined(changes.map((c) => t(`viewer.change.${c}`)));

/** The mark on a turned tile, "90°", as GridTile's badge; none for a file that is not turned. */
export const turnBadge = (turn: Turn): { badge?: string } =>
  turn === 0 ? {} : { badge: t("tile.turned", { degrees: turn * 90 }) };

/** The degrees of GridTile's turn: the thumbnail drawn turned, not made again; nothing for a file that is not turned. */
export const tileTurn = (turn: Turn): { turn?: 90 | 180 | 270 } => (turn === 0 ? {} : { turn: TURNS[turn] });

const TURNS = { 1: 90, 2: 180, 3: 270 } as const satisfies Record<Exclude<Turn, 0>, 90 | 180 | 270>;
