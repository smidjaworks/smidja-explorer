import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import { BlockView } from "./BlockView";
import type { BlockEnv } from "./env";
import { useForms, useHeldFor, type FocusAsk } from "./forms";
import type { BlockHost, Press } from "./host";
import type { ActionsBlock, Block } from "./types";

/** A block's key among its siblings: its id when it has one, so a patch keeps its state, else its place. */
export const blockKey = (block: Block, i: number): string => (block.id === undefined ? `#${i}` : `id:${block.id}`);

/** The press with the view's ticks added: the files as values.files, the rows as values.items; a value of that name the press has stays. */
export function withPicks(press: Press, files: readonly number[], items: readonly string[]): Press {
  const values = { ...press.values };
  if (files.length > 0 && !("files" in values)) values["files"] = files;
  if (items.length > 0 && !("items" in values)) values["items"] = items;
  return { ...press, values };
}

/** What can be ticked in a view now: the files of its files blocks and the rows of its tables with select many. */
export interface Pickable {
  files: ReadonlySet<number>;
  items: ReadonlySet<string>;
}

/** The files and rows a view's blocks can tick, also inside a section or a card. */
export function pickable(
  blocks: readonly Block[],
  into: { files: Set<number>; items: Set<string> } = { files: new Set(), items: new Set() },
): Pickable {
  for (const b of blocks) {
    if (b.type === "files" && b.select === "many") b.refs.forEach((r) => into.files.add(r));
    else if (b.type === "table" && b.select === "many") b.rows.forEach((r) => into.items.add(r.id));
    else if (b.type === "section" || b.type === "card") pickable(b.blocks, into);
  }
  return into;
}

/** The ids of the sections that hold the form, outermost first; empty when it is in none. */
export function sectionsHolding(blocks: readonly Block[], form: string): string[] {
  for (const b of blocks) {
    if (b.type === "form" && b.id === form) return [];
    if (b.type !== "section" && b.type !== "card") continue;
    const inner = sectionsHolding(b.blocks, form);
    const found = inner.length > 0 || b.blocks.some((x) => x.type === "form" && x.id === form);
    if (found) return b.type === "section" ? [b.id, ...inner] : inner;
  }
  return [];
}

/** The ticks of a view: what the owner ticked, less what a patch took away; dropped from the state as well. */
function usePicks<T>(picked: readonly T[], live: ReadonlySet<T>, set: (next: readonly T[]) => void): readonly T[] {
  const kept = picked.filter((p) => live.has(p));
  const stale = kept.length !== picked.length;
  useEffect(() => {
    if (stale) set(kept);
  });
  return stale ? kept : picked;
}

/** A view's blocks with its foot apart: the last actions block with align end, which a dialog draws as its own foot (board 198, rule 3). */
export function footOf(blocks: readonly Block[]): { body: readonly Block[]; foot: ActionsBlock | undefined } {
  const at = blocks.findLastIndex((b) => b.type === "actions" && b.align === "end");
  const foot = blocks[at];
  if (foot?.type !== "actions") return { body: blocks, foot: undefined };
  return { body: blocks.filter((_, i) => i !== at), foot };
}

/** A place that draws the view's foot itself (a dialog): handed the body drawn, the foot's block and what the blocks are drawn with. */
export type FootFrame = (body: JSX.Element, foot: ActionsBlock | undefined, env: BlockEnv) => JSX.Element;

export interface ViewBlocksProps {
  /** The view's blocks, as the app checked them. */
  blocks: readonly Block[];
  host: BlockHost;
  /** The last reply's errors, by "<form>.<field>": shown under the fields, the first taking the focus. */
  errors?: Readonly<Record<string, string>>;
  /** Counts the whole views the place drew (a view reply); a new count drops the forms' values, a patch keeps them. */
  viewCount?: number;
  /** Draws the view's foot apart, around the body (footOf); without it the foot is drawn as its blocks. */
  frame?: FootFrame;
  /** The view's id: a view of another id starts its folds and ticks over, one of the same id keeps them. */
  viewId?: string;
}

const NO_FOLDS: ReadonlyMap<string, boolean> = new Map();
const NO_PICKS: readonly never[] = [];

/** What a view keeps of its folds and ticks, for its id. */
function useViewState(viewId: string): {
  folds: ReadonlyMap<string, boolean>;
  setFolds: (update: (now: ReadonlyMap<string, boolean>) => ReadonlyMap<string, boolean>) => void;
  ticked: readonly number[];
  pickFiles: (next: readonly number[]) => void;
  chosen: readonly string[];
  pickItems: (next: readonly string[]) => void;
} {
  const [folds, setFolds] = useHeldFor<string, ReadonlyMap<string, boolean>>(viewId, NO_FOLDS);
  const [ticked, setTicked] = useHeldFor<string, readonly number[]>(viewId, NO_PICKS);
  const [chosen, setChosen] = useHeldFor<string, readonly string[]>(viewId, NO_PICKS);
  return {
    folds,
    setFolds,
    ticked,
    pickFiles: (next) => setTicked(() => next),
    chosen,
    pickItems: (next) => setChosen(() => next),
  };
}

/** An extension's view drawn: its blocks one under another, and what it keeps across patches (folds, ticks, forms). */
export function ViewBlocks({ blocks, host, errors, viewCount = 0, frame, viewId = "" }: ViewBlocksProps): JSX.Element {
  const { folds, setFolds, ticked, pickFiles, chosen, pickItems } = useViewState(viewId);
  const live = pickable(blocks);
  const pickedFiles = usePicks(ticked, live.files, pickFiles);
  const pickedItems = usePicks(chosen, live.items, pickItems);
  const forms = useForms(blocks, errors, viewCount);
  useUnfoldFor(forms.focus, blocks, setFolds);
  const env: BlockEnv = {
    ...host,
    press: (press) => host.press(withPicks(press, pickedFiles, pickedItems)),
    nested: false,
    drawInner: (inner, heading) => <BlockList blocks={inner} env={{ ...env, nested: true }} heading={heading} />,
    folded: (id, start) => folds.get(id) ?? start,
    setFold: (id, open) => setFolds((now) => new Map(now).set(id, open)),
    pickedFiles,
    pickFiles,
    pickedItems,
    pickItems,
    forms,
  };
  if (!frame) return <BlockList blocks={blocks} env={env} />;
  const { body, foot } = footOf(blocks);
  return frame(<BlockList blocks={body} env={env} />, foot, env);
}

/** A field in error asks the focus: the sections that hold its form are opened, so the form is drawn and takes it. */
function useUnfoldFor(
  ask: FocusAsk | null,
  blocks: readonly Block[],
  setFolds: (next: (now: ReadonlyMap<string, boolean>) => ReadonlyMap<string, boolean>) => void,
): void {
  useEffect(() => {
    if (!ask) return;
    const ids = sectionsHolding(blocks, ask.key.slice(0, ask.key.indexOf(".")));
    if (ids.length > 0) setFolds((now) => new Map([...now, ...ids.map((id): [string, boolean] => [id, true])]));
    // Only a new ask opens them: the blocks are read from that render.
  }, [ask]);
}

export interface BlockListProps {
  blocks: readonly Block[];
  env: BlockEnv;
  /** The title the blocks stand under (a section's, a card's), until a heading among them. */
  heading?: string | undefined;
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

/** The words each block stands under: the last heading before it, else the title the list starts under. */
export function headingsOf(blocks: readonly Block[], start: string | undefined): (string | undefined)[] {
  let now = start;
  return blocks.map((b) => {
    const at = now;
    if (b.type === "heading") now = b.text;
    return at;
  });
}

/** Blocks top to bottom, space-3 apart; cards next to each other wrap into columns in a tab. */
export function BlockList({ blocks, env, heading }: BlockListProps): JSX.Element {
  const runs = blockRuns(blocks, env.place === "tab" && !env.nested);
  const headings = headingsOf(blocks, heading);
  return (
    <div class="xb-view">
      {runs.map((run) => (
        <RunView key={runKey(run)} run={run} env={env} headings={headings} />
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
  /** The words each block of the list stands under, by its place. */
  headings: readonly (string | undefined)[];
}

/** One run: a block alone, or cards side by side. */
function RunView({ run, env, headings }: RunViewProps): JSX.Element {
  const drawn = run.blocks.map((block, i) => (
    <BlockView key={blockKey(block, run.at + i)} block={block} env={{ ...env, heading: headings[run.at + i] }} />
  ));
  return run.blocks.length === 1 ? <>{drawn}</> : <div class="xb-cards">{drawn}</div>;
}
