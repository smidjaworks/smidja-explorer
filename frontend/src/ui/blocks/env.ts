// What every block is drawn with: the place's host and what the view keeps
// across patches while it is shown (ViewBlocks holds it): the folds of its
// sections by id, the files and the rows ticked, sent with every press, and
// its forms' values and error lines.

import type { JSX } from "preact";
import type { FormsAccess } from "./forms";
import type { BlockHost } from "./host";
import type { Block } from "./types";

export interface BlockEnv extends BlockHost {
  /** Inside a section or a card: a group there is drawn as its blocks (one level deep). */
  nested: boolean;
  /** Draws the blocks a section or a card holds, one level deep, under its title (BlockView, handed in to keep imports one way). */
  drawInner: (blocks: readonly Block[], heading?: string) => JSX.Element;
  /** The words the block stands under: the heading before it, else its section's or card's title; names a list or a table. */
  heading?: string | undefined;
  /** A section's fold, the owner's when he turned it, else its starting one. */
  folded: (id: string, start: boolean) => boolean;
  setFold: (id: string, open: boolean) => void;
  /** The files ticked in a files block with select many (values.files). */
  pickedFiles: readonly number[];
  pickFiles: (refs: readonly number[]) => void;
  /** The rows ticked in a table with select many (values.items). */
  pickedItems: readonly string[];
  pickItems: (ids: readonly string[]) => void;
  /** The forms' values, error lines and focus (forms.ts). */
  forms: FormsAccess;
}

/** The props of every block's component: its block and what it is drawn with. */
export interface BlockProps<B> {
  block: B;
  env: BlockEnv;
}
