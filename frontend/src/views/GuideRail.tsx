// The Guide tab's left column (boards 139 and 141): the search over the
// contents, a Disclosure a chapter with its articles as SidebarRows, the
// chapter read open; while searching, the results in its place on the one
// Table, or the plain EmptyState naming what was typed. Under the medium
// breakpoint, a Contents picker and the search's icon over the article.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type * as api from "../api";
import { run } from "../commands";
import { hintOf } from "../commandtext";
import * as g from "../guide";
import { t } from "../i18n";
import { Button, Disclosure, EmptyState, Field, Menu, Picker, SidebarRow, Table, type TableColumn } from "../ui";
import { useFocusOn } from "./focusOn";

/** The left column: the search, then the contents or what it found. */
export function GuideRail(): JSX.Element {
  return (
    <nav class="panel guide__rail" aria-label={t("guide.contents")}>
      <GuideSearch />
      {g.hits.value === null ? <Contents /> : <Found hits={g.hits.value} />}
    </nav>
  );
}

/** The guide's search: Ctrl+F; Escape empties it and gives the contents back. */
function GuideSearch(): JSX.Element {
  const box = useFocusOn(g.findFocus);
  return (
    <div ref={box}>
      <Field
        search
        aria-label={t("guide.search")}
        placeholder={t("guide.search")}
        keyHint={hintOf("guide", "find") ?? ""}
        value={g.query.value}
        onChange={(text) => void g.search(text)}
      />
    </div>
  );
}

/** Every chapter, the one read open, the others folded with their counts. */
function Contents(): JSX.Element {
  const chapters = g.contents.value?.chapters ?? [];
  return (
    <div class="guide__contents">
      {chapters.map((c) => (
        <Chapter key={c.title} chapter={c} />
      ))}
    </div>
  );
}

export interface ChapterProps {
  chapter: api.GuideChapter;
}

/** A chapter: open while it holds the article read, until the owner folds or opens it. */
function Chapter({ chapter }: ChapterProps): JSX.Element {
  const articles = chapter.articles ?? [];
  const holds = articles.some((a) => a.id === g.at.value.id);
  const [open, setOpen] = useState<boolean | null>(null);
  return (
    <Disclosure
      level={3}
      look="sidebar"
      title={chapter.title}
      count={String(articles.length)}
      open={open ?? holds}
      onToggle={setOpen}
    >
      {articles.map((a) => (
        <SidebarRow key={a.id} label={a.title} current={a.id === g.at.value.id} onClick={() => g.go({ id: a.id })} />
      ))}
    </Disclosure>
  );
}

type Column = "article" | "matches";

const columns = (): TableColumn<Column>[] => [
  { key: "article", label: t("guide.col.article"), width: "minmax(0, 1fr)" },
  { key: "matches", label: t("guide.col.matches"), width: "var(--column-count)", align: "end", mono: true },
];

export interface FoundProps {
  hits: readonly api.GuideHit[];
}

/** What the search found: how many, then a row an article with the section that matched; or nothing. */
function Found({ hits }: FoundProps): JSX.Element {
  const text = g.query.value.trim();
  if (hits.length === 0) {
    return (
      <EmptyState
        plain
        icon="search"
        title={t("guide.none", { text })}
        action={t("guide.clear")}
        onAction={g.clearSearch}
      >
        {t("guide.none.hint")}
      </EmptyState>
    );
  }
  return (
    <>
      <span class="guide__count">{t("guide.found", { count: hits.length, text })}</span>
      <Table
        aria-label={t("guide.found.label")}
        columns={columns()}
        rows={hits}
        wrap
        chosen={hits[g.cursor.value]?.id ?? ""}
        draw={(h) => ({
          key: h.id,
          cells: [h.sectionTitle ? t("guide.hit", { title: h.title, section: h.sectionTitle }) : h.title, h.matches],
        })}
        onChoose={(h) => g.openHit(hits.indexOf(h))}
        onOpen={(h) => g.openHit(hits.indexOf(h))}
      />
    </>
  );
}

/** Under the medium breakpoint: the contents as a menu of chapters and articles over the article, and the search's icon. */
export function GuidePicker(): JSX.Element {
  const [menu, setMenu] = useState(false);
  const a = g.article.value;
  return (
    <div class="panel guide__picker">
      <div class="guide__pickerbar">
        <Picker
          label={t("guide.contentsPicker")}
          value={a ? t("guide.hit", { title: a.title, section: a.chapter }) : ""}
          fill
          expanded={menu}
          onClick={() => setMenu(!menu)}
        />
        <Button
          variant="plain"
          icon="search"
          iconOnly
          aria-label={t("guide.search")}
          title={t("guide.search")}
          onClick={() => (g.searching.value ? (g.searching.value = false) : run("guide", "find"))}
        />
      </div>
      {menu ? <ContentsMenu close={() => setMenu(false)} /> : null}
      {g.searching.value || g.hits.value !== null ? <GuideRail /> : null}
    </div>
  );
}

export interface ContentsMenuProps {
  close: () => void;
}

/** The contents as a menu: a chapter a line, its articles in its own menu beside it. */
function ContentsMenu({ close }: ContentsMenuProps): JSX.Element {
  const chapters = g.contents.value?.chapters ?? [];
  const items = chapters.map((c) => ({
    label: c.title,
    active: (c.articles ?? []).some((a) => a.id === g.at.value.id),
    items: (c.articles ?? []).map((a) => ({ value: a.id, label: a.title, checked: a.id === g.at.value.id })),
  }));
  return (
    <Menu
      items={items}
      autoFocus
      aria-label={t("guide.contents")}
      onSelect={(id: string) => {
        close();
        g.go({ id });
      }}
      onClose={close}
    />
  );
}
