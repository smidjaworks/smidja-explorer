// Around the files of a search (board 37): the strip under the toolbar, one
// line (board 168) that says how many files match, then what the search's
// parts left out or added (a sentence, a colour, a size, a person), each
// with its link; the banner while the index is filled; and the empty state
// when nothing matches. Where the search looks is the menu at the search
// field's end (ToolbarMenus.tsx).

import type { JSX } from "preact";
import type { Sentence } from "../api";
import { listsCollection } from "../filter";
import { t } from "../i18n";
import * as missing from "../missing";
import * as views from "../savedviews";
import * as scope from "../scope";
import { partlyText } from "../palettes";
import * as person from "../personsearch";
import * as field from "../searchfield";
import { coverText, index, libraryCount } from "../searching";
import * as sizes from "../sizesearch";
import * as s from "../state";
import * as filtering from "../filtering";
import { openModels } from "../tabs";
import { Banner, Button, EmptyState } from "../ui";
import { NsfwHidden } from "./NsfwHidden";

/** The place of the open folder, for the scope rules. */
const place = (): scope.Place => ({ inLibrary: field.inLibrary(), expanded: s.isExpanded() });

/** "Search the whole library: N", while the search looks narrower and the whole library finds more. */
function WholeLibraryButton(): JSX.Element | null {
  const found = libraryCount.value;
  if (found === null || found <= s.ids.value.length || s.searched.value.search.scope === "library") return null;
  return (
    <Button variant="plain" size="sm" onClick={field.searchWholeLibrary}>
      {t("search.wholeLibrary", { found })}
    </Button>
  );
}

/** "Save as a view", or, while the open view was changed, "Save changes" and "Save as a new view" (board 40). */
function SaveButtons(): JSX.Element | null {
  if (!views.canSave()) return null;
  if (!views.changed()) {
    return (
      <Button variant="plain" size="sm" onClick={views.askSave}>
        {t("views.saveAs")}
      </Button>
    );
  }
  return (
    <>
      <Button size="sm" onClick={() => void views.saveChanges()}>
        {t("views.saveChanges")}
      </Button>
      <Button variant="plain" size="sm" onClick={views.askSave}>
        {t("views.saveAsNew")}
      </Button>
    </>
  );
}

/** A note of the strip: what a part of the search left out or added, and the link that acts on it. */
export interface StripNote {
  key: string;
  text: string;
  /** Said as a warning: the model has images left to read. */
  warn?: boolean;
  action?: { label: string; run: () => void };
}

/** The notes of the search's parts, in the order of the chips: the sentence, the colour, the size, the person. */
export function searchNotes(): StripNote[] {
  if (missing.shown.value) return [];
  return [sentenceNote(), colourNote(), sizeNote(), personNote()].filter((n): n is StripNote => n !== null);
}

/** The strip's count and its buttons: only while a library folder is searched, never in a collection. */
const scoped = (): boolean =>
  !listsCollection(filtering.filter.value) && scope.stripShown(s.searched.value.search, place());

/**
 * The search's one line under the toolbar: how many files match where it looks, what a size or a person left
 * out, the notes of its parts with their links, the way to the whole library and saving it as a view (board 168).
 */
export function ScopeStrip(): JSX.Element | null {
  const notes = searchNotes();
  const counted = scoped();
  if (!counted && notes.length === 0) return null;
  return (
    <div class="panel search-strip">
      <span class="search-strip__found">
        {counted ? (
          <span>{field.foundText(s.searched.value.search, s.ids.value.length, field.folderName())}</span>
        ) : null}
        {counted ? <LeftOut /> : null}
        {counted ? <Unsure /> : null}
        {notes.map((note) => (
          <Note key={note.key} note={note} />
        ))}
      </span>
      {counted ? (
        <span class="search-strip__more">
          <PersonButtons />
          <WholeLibraryButton />
          <SaveButtons />
        </span>
      ) : null}
    </div>
  );
}

export interface NoteProps {
  note: StripNote;
}

/** One note of the strip, with its link after it. */
function Note({ note }: NoteProps): JSX.Element {
  return (
    <span class={note.warn ? "search-strip__note search-strip__note--warn" : "search-strip__note"}>
      {note.text}
      {note.action ? (
        <Button variant="plain" size="xs" onClick={note.action.run}>
          {note.action.label}
        </Button>
      ) : null}
    </span>
  );
}

/** After the strip's count while a size is searched: how many files with no known size were left out (board 114). */
function LeftOut(): JSX.Element | null {
  const text = field.leftOutText(s.searched.value.search);
  return text === undefined ? null : <span class="search-strip__left-out">{text}</span>;
}

/** After the strip's count while a person is found by face: how many more are Not sure (board 159). */
function Unsure(): JSX.Element | null {
  const text = person.unsureText(s.searched.value.search);
  return text === undefined ? null : <span class="search-strip__left-out">{text}</span>;
}

/** "Only by face: N" and "Review N" while a person is found by face (board 159): the pictures recognised and not tagged yet, and the Not sure ones in Review. */
function PersonButtons(): JSX.Element | null {
  const p = person.stripPerson(s.searched.value.search);
  if (!p) return null;
  return (
    <>
      {p.byFace > 0 ? (
        <Button variant="plain" size="sm" onClick={() => person.onlyByFace(p)}>
          {t("person.onlyByFace", { count: p.byFace })}
        </Button>
      ) : null}
      {p.unsure > 0 ? (
        <Button variant="plain" size="sm" onClick={() => person.reviewUnsure(p)}>
          {t("person.review", { count: p.unsure })}
        </Button>
      ) : null}
    </>
  );
}

/** Of a person (board 159): why the person is found by the tag alone, with the way to the switch or the models, or that faces are still looked for. */
function personNote(): StripNote | null {
  const banner = person.bannerOf(s.searched.value.search, field.inLibrary());
  if (!banner) return null;
  return { key: "person", text: banner.text, ...(banner.action ? { action: banner.action } : {}) };
}

/** Above the results while the index does not cover every library file yet. */
export function IndexBanner(): JSX.Element | null {
  if (!s.searched.value.search.active) return null;
  const text = coverText(index.value);
  return text === null ? null : <Banner>{text}</Banner>;
}

/** What the sources of a sentence leave out (board 86): searched by one alone, or the images not described yet; null when both read every image. */
function sourcesText(sentence: Sentence): string | null {
  const [only, other] = sentence.sources;
  if (other === undefined)
    return only === "caption" ? t("search.sentence.captionOnly") : t("search.sentence.imageOnly");
  if (sentence.described >= sentence.images) return null;
  return t("search.sentence.described", { described: sentence.described, count: sentence.images });
}

/** Of a sentence (boards 73, 86): the way to Models while no model reads it, how many images the model has not read yet, or what the sources leave out. */
function sentenceNote(): StripNote | null {
  const { sentence } = s.searched.value.search;
  if (!sentence.asked) return null;
  if (sentence.reason !== "") {
    return {
      key: "sentence",
      text: t("search.sentence.banner"),
      action: { label: t("search.sentence.openModels"), run: openModels },
    };
  }
  const pictures = sentence.sources.length === 0 || sentence.sources.includes("image");
  if (pictures && sentence.read < sentence.images)
    return {
      key: "sentence",
      warn: true,
      text: t("search.sentence.unread", { read: sentence.read, count: sentence.images }),
    };
  const text = sentence.sources.length > 0 ? sourcesText(sentence) : null;
  return text === null ? null : { key: "sentence", text };
}

/** Of a colour search while the palette job has images left (board 78). */
function colourNote(): StripNote | null {
  const text = partlyText();
  return text === null ? null : { key: "colour", text };
}

/** Of a size search while the worker has files of the scope left to read (board 114). */
function sizeNote(): StripNote | null {
  const { size } = s.searched.value.search;
  return size.asked && size.unread > 0 ? { key: "size", text: t("size.unread", { count: size.unread }) } : null;
}

/** A size search that found nothing (board 114): how many files the other terms allow, and "Clear the sizes". */
function SizeEmpty(): JSX.Element {
  const { search } = s.searched.value;
  const others = search.size.others;
  return (
    <div class="state">
      <EmptyState
        plain
        icon="dimensions"
        title={field.emptyTitle(search, field.folderName())}
        action={t("size.clear")}
        onAction={sizes.clear}
      >
        <NsfwHidden />
        {others > 0 ? t("size.empty.hint", { count: others }) : t("size.empty.none")}
      </EmptyState>
    </div>
  );
}

/** A search that found nothing: where it looked, a hint, and the way to the whole library unless it looked there; of a colour search, with the palette icon (board 78); of a size search, its own (board 114). */
export function SearchEmpty(): JSX.Element {
  const { search } = s.searched.value;
  if (search.size.asked && !search.colours && field.unknownText(search) === undefined) return <SizeEmpty />;
  const narrower = search.scope !== "library";
  return (
    <div class="state">
      <EmptyState
        plain
        icon={search.colours ? "palette" : "search"}
        title={field.emptyTitle(search, field.folderName())}
        {...(narrower ? { action: t("search.empty.wholeLibrary"), onAction: field.searchWholeLibrary } : {})}
      >
        <NsfwHidden />
        {t(search.colours ? "colour.empty.hint" : "search.empty.hint")}
      </EmptyState>
    </div>
  );
}
