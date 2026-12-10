import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { BlockView } from "./BlockView";
import type { BlockEnv } from "./env";
import { useForms } from "./forms";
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
  /** The last reply's errors, by "<form>.<field>": shown under the fields, the first taking the focus. */
  errors?: Readonly<Record<string, string>>;
  /** Counts the whole views the place drew (a view reply); a new count drops the forms' values, a patch keeps them. */
  viewCount?: number;
}

/** An extension's view drawn: its blocks one under another, and what it keeps across patches (folds, ticks, forms). */
export function ViewBlocks({ blocks, host, errors, viewCount = 0 }: ViewBlocksProps): JSX.Element {
  const [folds, setFolds] = useState<ReadonlyMap<string, boolean>>(new Map());
  const [pickedFiles, pickFiles] = useState<readonly number[]>([]);
  const [pickedItems, pickItems] = useState<readonly string[]>([]);
  const forms = useForms(blocks, errors, viewCount);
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
    forms,
  };
  return <BlockList blocks={blocks} env={env} />;
}

export interface BlockListProps {
  blocks: readonly Block[];
  env: BlockEnv;
}

/** Runs of blocks: a run of cards side by side in a tab, each other block alone. */
export function blockRuns(blocks: readonly Block[], cardsSideBySide: boolean): { at: number; blocks: Block[] }[] {
  const runs: { at: number; blocks: Block[] }[] = [];
  blocks.forEach((block, i) => {
    const last = runs.at(-1);
    const card = cardsSideBySide && block.type === "card";
    if (card && last && last.blocks[0]?.type === "card") last.blocks.push(block);
    else runs.push({ at: i, blocks: [block] });
  });
  return runs;
}

/** Blocks top to bottom, space-3 apart; cards next to each other wrap into columns in a tab. */
export function BlockList({ blocks, env }: BlockListProps): JSX.Element {
  const runs = blockRuns(blocks, env.place === "tab" && !env.nested);
  return (
    <div class="xb-view">
      {runs.map((run) => (
        <RunView key={runKey(run)} run={run} env={env} />
      ))}
    </div>
  );
}

/** A run's key: its block's when alone, so a patch keeps the block's state wherever the run is. */
function runKey(run: { at: number; blocks: readonly Block[] }): string {
  const first = run.blocks[0];
  return first && run.blocks.length === 1 ? blockKey(first, run.at) : `cards#${run.at}`;
}

export interface RunViewProps {
  run: { at: number; blocks: readonly Block[] };
  env: BlockEnv;
}

/** One run: a block alone, or cards side by side. */
function RunView({ run, env }: RunViewProps): JSX.Element {
  const drawn = run.blocks.map((block, i) => <BlockView key={blockKey(block, run.at + i)} block={block} env={env} />);
  return run.blocks.length === 1 ? <>{drawn}</> : <div class="xb-cards">{drawn}</div>;
}
