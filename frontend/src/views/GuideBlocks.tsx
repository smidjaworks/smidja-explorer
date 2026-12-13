// An article's body as the design system draws it (board 140, D1): plain
// headings, paragraphs and lists set by the Article, and between them only
// Callout, Figure, KeyHints, PropertyList, Facts and Snippet; a key in a
// sentence is a key Badge, a word the search found is marked (board 141). A
// link to another article opens it in the tab; one to the web, in the
// browser. The only markup written here is the article's own.

import type { JSX } from "preact";
import * as api from "../api";
import { copySnippet, go, openLink } from "../guide";
import { t } from "../i18n";
import { Badge, Callout, Facts, Figure, KeyHints, Marked, PropertyList, Snippet } from "../ui";
import { copyWords } from "../ui/blocks/copywords";

export interface GuideBlocksProps {
  blocks: readonly api.GuideBlock[] | null;
}

/** The blocks, in order. */
export function GuideBlocks({ blocks }: GuideBlocksProps): JSX.Element {
  return (
    <>
      {(blocks ?? []).map((b, i) => (
        <GuideBlock key={i} block={b} />
      ))}
    </>
  );
}

export interface GuideBlockProps {
  block: api.GuideBlock;
}

/** One block, by its kind. */
function GuideBlock({ block: b }: GuideBlockProps): JSX.Element | null {
  switch (b.kind) {
    case "paragraph":
      return (
        <p>
          <Runs runs={b.runs} />
        </p>
      );
    case "heading":
      return <Heading block={b} />;
    case "related":
      return <h3 id={sectionId("related")}>{t("guide.related")}</h3>;
    case "list":
      return <List block={b} />;
    case "callout":
      return <GuideCallout block={b} />;
    case "figure":
      return <Figure src={b.src ?? ""} width={b.width ?? 0} height={b.height ?? 0} caption={b.text ?? ""} />;
    default:
      return <RowsBlock block={b} />;
  }
}

/** A section's element ID in the page, from its anchor: what On this page and a link scroll to. */
export const sectionId = (id: string): string => `guide-${id}`;

/** An h2, a section with its anchor, or an h3. */
function Heading({ block: b }: GuideBlockProps): JSX.Element {
  const runs = <Runs runs={b.runs} />;
  return b.level === 2 ? <h2 id={sectionId(b.id ?? "")}>{runs}</h2> : <h3>{runs}</h3>;
}

/** A list, numbered or not, each item its blocks. */
function List({ block: b }: GuideBlockProps): JSX.Element {
  const items = (b.items ?? []).map((it, i) => (
    <li key={i}>
      <ItemBlocks blocks={it.blocks} />
    </li>
  ));
  return b.ordered ? <ol>{items}</ol> : <ul>{items}</ul>;
}

/** An item's blocks: a lone paragraph is the item's own text, not a paragraph in it. */
function ItemBlocks({ blocks }: GuideBlocksProps): JSX.Element {
  const list = blocks ?? [];
  const only = list[0];
  if (list.length === 1 && only?.kind === "paragraph") return <Runs runs={only.runs} />;
  return <GuideBlocks blocks={list} />;
}

/** A note, a tip or a caution. */
function GuideCallout({ block: b }: GuideBlockProps): JSX.Element {
  const tone = b.tone === "tip" || b.tone === "caution" ? b.tone : "note";
  return (
    <Callout tone={tone} label={t(`guide.callout.${tone}`)} {...(b.title ? { title: b.title } : {})}>
      <ItemBlocks blocks={b.blocks} />
    </Callout>
  );
}

/** A keys block, props, facts, something to copy, or a part only the guide on the web draws. */
function RowsBlock({ block: b }: GuideBlockProps): JSX.Element | null {
  const rows = b.rows ?? [];
  switch (b.kind) {
    case "keys":
      return <KeyHints layout="column" items={rows.map((r) => ({ keys: r.keys ?? [], text: r.value }))} />;
    case "props":
      return <PropertyList items={rows.map((r) => ({ label: r.label, value: r.value, mono: r.mono }))} />;
    case "facts":
      return (
        <Facts items={rows.map((r) => ({ label: r.label, value: r.value, ...(r.note ? { note: r.note } : {}) }))} />
      );
    case "code":
      return (
        <Snippet {...copyWords()} onCopy={() => copySnippet(b.text ?? "")}>
          {b.text ?? ""}
        </Snippet>
      );
    case "web":
      return <p class="guide__web">{t("guide.web")}</p>;
  }
  return null;
}

export interface RunsProps {
  runs: readonly api.GuideRun[] | null;
}

/** A paragraph's text, each piece set as it is written. */
export function Runs({ runs }: RunsProps): JSX.Element {
  return (
    <>
      {(runs ?? []).map((r, i) => (
        <Run key={i} run={r} />
      ))}
    </>
  );
}

export interface RunProps {
  run: api.GuideRun;
}

/** One piece: the words, marked where the search found them, then bold, italic, code, a key (marked whole where the search found it), a link around them. */
function Run({ run: r }: RunProps): JSX.Element {
  let out: JSX.Element = <Marked text={r.text} marks={r.marks ?? []} />;
  if (r.key) {
    out = (
      <Badge variant="key" marked={(r.marks ?? []).length > 0}>
        {out}
      </Badge>
    );
  }
  if (r.code) out = <code>{out}</code>;
  if (r.em) out = <em>{out}</em>;
  if (r.strong) out = <strong>{out}</strong>;
  if (r.article || r.href) out = <RunLink run={r}>{out}</RunLink>;
  return out;
}

export interface RunLinkProps extends RunProps {
  children: JSX.Element;
}

/** A link: another article or a section, in the tab; the web, in the browser. */
function RunLink({ run: r, children }: RunLinkProps): JSX.Element {
  const open = (event: MouseEvent): void => {
    event.preventDefault();
    if (r.href) openLink(r.href);
    else if (r.article) go(r.section ? { id: r.article, section: r.section } : { id: r.article });
  };
  return (
    <a href={r.href ?? `#${sectionId(r.section ?? "")}`} onClick={open}>
      {children}
    </a>
  );
}
