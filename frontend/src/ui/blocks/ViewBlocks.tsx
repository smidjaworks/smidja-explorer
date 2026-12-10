import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { BlockView } from "./BlockView";
import type { BlockEnv } from "./env";
import type { BlockHost, Press } from "./host";
import type { Block } from "./types";

/** A block's key among its siblings: its id when it has one, so a patch keeps its state, else its place. */
export const blockKey = (block: Block, i: number): string => (block.id === undefined ? `#${i}` : `id:${block.id}`);

/** The press with the view's ticks added: the files as values.files, the rows as values.items. */
export function withPicks(press: Press, files: readonly number[], items: readonly string[]): Press {
  const values = { ...press.values };
  if (files.length > 0) values["files"] = files;
  if (items.length > 0) values["items"] = items;
  return { ...press, values };
}

export interface ViewBlocksProps {
  /** The view's blocks, as the app checked them. */
  blocks: readonly Block[];
  host: BlockHost;
}

/** An extension's view drawn: its blocks one under another, and what it keeps across patches (folds, ticks). */
export function ViewBlocks({ blocks, host }: ViewBlocksProps): JSX.Element {
  const [folds, setFolds] = useState<ReadonlyMap<string, boolean>>(new Map());
  const [pickedFiles, pickFiles] = useState<readonly number[]>([]);
  const [pickedItems, pickItems] = useState<readonly string[]>([]);
  const env: BlockEnv = {
    ...host,
    press: (press) => host.press(withPicks(press, pickedFiles, pickedItems)),
    nested: false,
    drawInner: (inner) => <BlockList blocks={inner} env={{ ...env, nested: true }} />,
    folded: (id, start) => folds.get(id) ?? start,
    setFold: (id, open) => setFolds((now) => new Map(now).set(id, open)),
    pickedFiles,
    pickFiles,
    pickedItems,
    pickItems,
  };
  return <BlockList blocks={blocks} env={env} />;
}

export interface BlockListProps {
  blocks: readonly Block[];
  env: BlockEnv;
}

/** Blocks top to bottom, space-3 apart. */
export function BlockList({ blocks, env }: BlockListProps): JSX.Element {
  return (
    <div class="xb-view">
      {blocks.map((block, i) => (
        <BlockView key={blockKey(block, i)} block={block} env={env} />
      ))}
    </div>
  );
}
