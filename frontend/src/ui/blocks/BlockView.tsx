import type { JSX } from "preact";
import type { BlockProps } from "./env";
import {
  EmptyBlockView,
  FactsBlockView,
  FieldsBlockView,
  NoticeBlockView,
  ProgressBlockView,
  StatusBlockView,
} from "./StateBlocks";
import { HeadingBlockView, SnippetBlockView, TextBlockView } from "./TextBlocks";
import type { Block } from "./types";

/** A block of a type this app does not draw: the notice that the extension needs a newer app. */
export function NewerBlockView({ env }: Omit<BlockProps<unknown>, "block">): JSX.Element {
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
      return <NewerBlockView env={env} />;
  }
}
