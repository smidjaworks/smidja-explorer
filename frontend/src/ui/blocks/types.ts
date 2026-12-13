// The blocks of an extension's view as the renderer takes them: the types
// generated from the explorer profile's schema (schema.gen.ts, by
// scripts/blocktypes.mjs), the one union of them, and the few fields the app
// adds when Go checks a view (internal/extensions/blocks): the Markdown tree
// of a text, the files left out of a files block, the app's own notices, the
// tags the library has, an image's address.

import type * as gen from "./schema.gen";

export type ActionItem = gen.ActionItem;
export type StatusValue = gen.StatusValue;
export type FormField = gen.FormField;

/** A piece of a text's Markdown, parsed in Go (never HTML): blocks of inline runs. */
export type MarkNode =
  | { kind: "paragraph"; children: readonly MarkNode[] }
  | { kind: "bullets"; children: readonly MarkNode[] }
  | { kind: "numbers"; start?: number; children: readonly MarkNode[] }
  | { kind: "item"; children: readonly MarkNode[] }
  | { kind: "text"; text: string }
  | { kind: "strong"; children: readonly MarkNode[] }
  | { kind: "em"; children: readonly MarkNode[] }
  | { kind: "code"; text: string }
  | { kind: "link"; href: string; children: readonly MarkNode[] };

export type HeadingBlock = gen.BlockHeading;
/** With markdown, tree is the subset parsed by the app; without it the text is drawn plain. */
export interface TextBlock extends gen.BlockText {
  tree?: readonly MarkNode[];
}
export type SnippetBlock = gen.BlockSnippet;
export type FieldsBlock = gen.BlockFields;
export type FactsBlock = gen.BlockFacts;
export type StatusBlock = gen.BlockStatus;
/** The codes of the app's own notices, in place of a block it does not draw. */
export type NoticeCode = "newer" | "place" | "image";
/** A notice of the tool's (text), or the app's own (code, about: the block type it stands for); more: past three. */
export interface NoticeBlock extends Omit<gen.BlockNotice, "text"> {
  text?: string;
  code?: NoticeCode;
  about?: string;
  more?: number;
}
export type ProgressBlock = gen.BlockProgress;
export type EmptyBlock = gen.BlockEmpty;
export type ListBlock = gen.BlockList;
export type ListItem = ListBlock["items"][number];
export type TableBlock = gen.BlockTable;
export type TableColumnSpec = TableBlock["columns"][number];
export type TableRowSpec = TableBlock["rows"][number];
export type TableCellValue = TableRowSpec["cells"][string];
export type FormBlock = gen.BlockForm;
export type ActionsBlock = gen.BlockActions;
/** A group that folds; its blocks one level deep. */
export interface SectionBlock extends Omit<gen.BlockSection, "blocks"> {
  blocks: readonly Block[];
}
/** A raised box of one thing; its blocks one level deep. */
export interface CardBlock extends Omit<gen.BlockCard, "blocks"> {
  blocks: readonly Block[];
}
/** src: where the app serves the picture from, in place of data, as Go hands a view to the UI; spot: a hotspot's place in the tool's list, when the check left one before it out. */
export interface ImageBlock extends Omit<gen.BlockImage, "data" | "hotspots"> {
  data?: string;
  src?: string;
  hotspots?: (NonNullable<gen.BlockImage["hotspots"]>[number] & { spot?: number })[];
}
export type ChartBlock = gen.BlockChart;
/** src: where the app serves the component from, set by Go after its check (a tool's own is never taken); html never reaches the window. */
export interface CanvasBlock extends gen.BlockCanvas2 {
  src?: string;
}
/** hidden: how many refs Go left out (not in the library, outside the extension's folders, hidden). */
export interface FilesBlock extends gen.BlockFiles {
  hidden?: number;
}
export type TagsBlock = gen.BlockTags;
export type SwatchesBlock = gen.BlockSwatches;

/** One block of a view. */
export type Block =
  | HeadingBlock
  | TextBlock
  | SnippetBlock
  | FieldsBlock
  | FactsBlock
  | StatusBlock
  | NoticeBlock
  | ProgressBlock
  | EmptyBlock
  | ListBlock
  | TableBlock
  | FormBlock
  | ActionsBlock
  | SectionBlock
  | CardBlock
  | ImageBlock
  | ChartBlock
  | CanvasBlock
  | FilesBlock
  | TagsBlock
  | SwatchesBlock;

/** Every block type the schema names; a type checked against the union in the test. */
export type BlockType = Block["type"];

/** A view checked by the app: knownTags are the names its blocks give that the library has. */
export interface View extends Omit<gen.View, "blocks"> {
  blocks: readonly Block[];
  knownTags?: readonly string[];
}
