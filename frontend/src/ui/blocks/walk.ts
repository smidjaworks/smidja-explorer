// The one walk over a view's blocks: which blocks hold others (a section, a
// card), as Go's walk has it (internal/extensions/blocks/walk.go).

import type { Block, FormBlock } from "./types";

/** A block that holds others. */
export type GroupBlock = Extract<Block, { blocks: readonly Block[] }>;

/** Whether a block holds others. */
export const isGroup = (b: Block): b is GroupBlock => b.type === "section" || b.type === "card";

/** Every block of a view in order, a group before the blocks in it. */
export const allBlocks = (blocks: readonly Block[]): Block[] =>
  blocks.flatMap((b) => (isGroup(b) ? [b, ...allBlocks(b.blocks)] : [b]));

/** Every form of a view, in order, also those in a section or a card. */
export const formsOf = (blocks: readonly Block[]): FormBlock[] =>
  allBlocks(blocks).filter((b): b is FormBlock => b.type === "form");
