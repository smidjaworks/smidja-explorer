// The text blocks of a view (components §4): heading, text, snippet.

import type { JSX } from "preact";
import { t } from "../../i18n";
import { Heading } from "../Heading";
import { Prose } from "../Prose";
import { Snippet } from "../Snippet";
import type { BlockProps } from "./env";
import { headingLevel } from "./host";
import type { HeadingBlock, MarkNode, SnippetBlock, TextBlock } from "./types";

/** A title over the blocks that follow, its level set by the place so a part of the viewer never shouts. */
export function HeadingBlockView({ block, env }: BlockProps<HeadingBlock>): JSX.Element {
  const level = headingLevel(env.place, block.level);
  return (
    <Heading level={level} title={block.text} flush={level === 3} {...(block.count ? { count: block.count } : {})} />
  );
}

/** Words, plain with their line breaks, or the Markdown subset Go parsed, drawn as elements and never as HTML. */
export function TextBlockView({ block, env }: BlockProps<TextBlock>): JSX.Element {
  const variant = env.place === "tab" ? "reading" : "body";
  const muted = block.muted === true;
  if (block.markdown !== true || block.tree === undefined) {
    return (
      <Prose as="p" variant={variant} muted={muted}>
        {block.text}
      </Prose>
    );
  }
  return (
    <Prose variant={variant} muted={muted}>
      <MarkNodes nodes={block.tree} openLink={env.openLink} />
    </Prose>
  );
}

export interface MarkNodesProps {
  nodes: readonly MarkNode[];
  openLink: (url: string) => void;
}

/** A run of Markdown nodes. */
export function MarkNodes({ nodes, openLink }: MarkNodesProps): JSX.Element {
  return (
    <>
      {nodes.map((node, i) => (
        <MarkNodeView key={i} node={node} openLink={openLink} />
      ))}
    </>
  );
}

export interface MarkNodeViewProps {
  node: MarkNode;
  openLink: (url: string) => void;
}

/** One Markdown node as its element; a link only to http or https, opened in the default browser. */
export function MarkNodeView({ node, openLink }: MarkNodeViewProps): JSX.Element {
  switch (node.kind) {
    case "text":
      return <>{node.text}</>;
    case "code":
      return <code class="ap-mono">{node.text}</code>;
    case "link":
      return <MarkLink href={node.href} nodes={node.children} openLink={openLink} />;
    default:
      return <MarkGroup node={node} openLink={openLink} />;
  }
}

export interface MarkGroupProps {
  node: Exclude<MarkNode, { kind: "text" | "code" | "link" }>;
  openLink: (url: string) => void;
}

/** A node that holds others: a paragraph, a list and its items, bold, italic. */
function MarkGroup({ node, openLink }: MarkGroupProps): JSX.Element {
  const inner = <MarkNodes nodes={node.children} openLink={openLink} />;
  switch (node.kind) {
    case "paragraph":
      return <p>{inner}</p>;
    case "bullets":
      return <ul>{inner}</ul>;
    case "numbers":
      return <ol start={node.start}>{inner}</ol>;
    case "item":
      return <li>{inner}</li>;
    case "strong":
      return <strong>{inner}</strong>;
    case "em":
      return <em>{inner}</em>;
  }
}

export interface MarkLinkProps {
  href: string;
  nodes: readonly MarkNode[];
  openLink: (url: string) => void;
}

/** A link of a text: the address on hover, a press opens it in the default browser; another scheme is plain text. */
function MarkLink({ href, nodes, openLink }: MarkLinkProps): JSX.Element {
  if (!/^https?:\/\//i.test(href)) return <MarkNodes nodes={nodes} openLink={openLink} />;
  return (
    <a
      href={href}
      title={t("ext.link.title", { url: href })}
      onClick={(event) => {
        event.preventDefault();
        openLink(href);
      }}
    >
      <MarkNodes nodes={nodes} openLink={openLink} />
    </a>
  );
}

/** Text to copy as it is, through the app's clipboard. */
export function SnippetBlockView({ block, env }: BlockProps<SnippetBlock>): JSX.Element {
  return (
    <Snippet
      {...(block.label ? { label: block.label } : {})}
      copyLabel={t("ext.copy")}
      copiedLabel={t("ext.copied")}
      onCopy={() => env.copy(block.text)}
    >
      {block.text}
    </Snippet>
  );
}
