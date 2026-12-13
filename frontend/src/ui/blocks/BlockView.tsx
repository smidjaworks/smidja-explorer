import type { JSX } from "preact";
import { CanvasBlockView } from "./CanvasBlock";
import type { BlockProps } from "./env";
import { FormBlockView } from "./FormBlock";
import { ActionsBlockView, CardBlockView, SectionBlockView } from "./GroupBlocks";
import { ListBlockView } from "./ListBlock";
import { ChartBlockView, ImageBlockView } from "./PictureBlocks";
import { FilesBlockView, SwatchesBlockView, TagsBlockView } from "./ProfileBlocks";
import {
  EmptyBlockView,
  FactsBlockView,
  FieldsBlockView,
  NoticeBlockView,
  ProgressBlockView,
  StatusBlockView,
} from "./StateBlocks";
import { TableBlockView } from "./TableBlock";
import { HeadingBlockView, SnippetBlockView, TextBlockView } from "./TextBlocks";
import type { Block } from "./types";

/** A block of a type this app does not draw: the notice that the extension needs a newer app. */
function NewerBlockView({ env }: Omit<BlockProps<unknown>, "block">): JSX.Element {
  return <NoticeBlockView block={{ type: "notice", code: "newer" }} env={env} />;
}

/** One block of a view, drawn by its type's component; a type it does not know as the "needs a newer app" notice. */
export function BlockView({ block, env }: BlockProps<Block>): JSX.Element {
  switch (block.type) {
    case "heading":
      return <HeadingBlockView block={block} env={env} />;
    case "text":
      return <TextBlockView block={block} env={env} />;
    case "snippet":
      return <SnippetBlockView block={block} env={env} />;
    case "fields":
      return <FieldsBlockView block={block} env={env} />;
    case "facts":
      return <FactsBlockView block={block} env={env} />;
    case "status":
      return <StatusBlockView block={block} env={env} />;
    case "notice":
      return <NoticeBlockView block={block} env={env} />;
    case "progress":
      return <ProgressBlockView block={block} env={env} />;
    case "empty":
      return <EmptyBlockView block={block} env={env} />;
    default:
      return <StructureBlockView block={block} env={env} />;
  }
}

/** The blocks of structure: lists, tables, pictures, groups and buttons; another type as the newer notice. */
function StructureBlockView({ block, env }: BlockProps<Block>): JSX.Element {
  switch (block.type) {
    case "list":
      return <ListBlockView block={block} env={env} />;
    case "table":
      return <TableBlockView block={block} env={env} />;
    case "image":
      return <ImageBlockView block={block} env={env} />;
    case "chart":
      return <ChartBlockView block={block} env={env} />;
    case "section":
      return <SectionBlockView block={block} env={env} />;
    case "card":
      return <CardBlockView block={block} env={env} />;
    case "form":
      return <FormBlockView block={block} env={env} />;
    case "actions":
      return <ActionsBlockView block={block} env={env} />;
    case "files":
      return <FilesBlockView block={block} env={env} />;
    case "tags":
      return <TagsBlockView block={block} env={env} />;
    case "swatches":
      return <SwatchesBlockView block={block} env={env} />;
    case "canvas":
      return <CanvasBlockView block={block} env={env} />;
    default:
      return <NewerBlockView env={env} />;
  }
}
